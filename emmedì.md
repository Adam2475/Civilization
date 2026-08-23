È comprensibile lo sconcerto: il progetto ha subìto una frammentazione critica in cui diverse strutture dati e logiche di simulazione si sono scollegate, rendendo il gioco non funzionante.

### Cosa è successo nel dettaglio (L'origine del problema)
Il tuo collega ha diviso il progetto in diversi package (`commands`, `models`, `game`), ma nel farlo ha commesso tre errori strutturali gravi:
1. **Sdoppiamento dello Stato del Gioco:** Ha creato due modelli paralleli che non si parlano. Da un lato c'è lo stato `models.Game` (usato in `main.go`, `game/loop.go` e `network/websocket.go`) che gestisce solo le connessioni di rete e una griglia di entità generiche (`models.Entity`). Dall'altro c'è `commands.GameState` (il vero motore RTS ereditato dal tuo codice, contenente le mappe di villici, risorse e strutture), che però **non viene mai inizializzato né aggiornato**.
2. **Ciclo di Simulazione Spento:** Il ciclo principale in `game/loop.go` si limita a mandare un tick vuoto senza mai chiamare la fisica di movimento delle unità (`updateVillagerMovement`) o di raccolta (`updateVillagerGathering`).
3. **Logica dei Comandi Assente:** Il file `router.go` del WebSocket aspetta una struttura generica chiamata `ClientCommand` (con un'azione "stats"), ignorando del tutto i veri messaggi inviati dal client TypeScript come `MOVE`, `HARVEST` e `BUILD`. Inoltre, il file contenente gli ordini (`orders.go`) è stato rimosso o non importato.

---

### Piano di Risoluzione
Per rimediare a questo problema senza stravolgere la nuova impostazione a cartelle del tuo collega, riunificheremo lo stato sotto un unico modello coerente: **`models.Game`**.

Elimineremo le strutture duplicate in `commands` (come `commands.GameState` e `commands.GameLoop`) e faremo operare tutte le logiche di movimento, raccolta e ordini direttamente su `models.Game`.

Di seguito trovi i file riscritti e corretti, pronti per essere sovrascritti.

---

### 1. Unificazione dello Stato del Gioco
Sovrascrivi **`Backend/models/game.go`** per ospitare le strutture dati e le mappe dell'RTS:

```go
package models

import "sync"

type Player struct {
	ID      uint32
	Name    string
	Wood    int
	Food    int
	Gold    int
	Stone   int
	SectorX int
	SectorY int
}

type Game struct {
	StateMutex   sync.RWMutex // RWMutex per letture e scritture concorrenti sicure
	WorldMap     *Map
	Users        []*User
	
	// Mappe di simulazione RTS centralizzate
	Players      map[uint32]*Player
	Villagers    map[uint32]*Villager
	Buildings    map[uint32]*Building
	Resources    map[uint32]*Resource

	NextID       int
	NextEntityID uint32
	Tick         int
	SectorSize   int
}

func (g *Game) GenerateUniqueID() uint32 {
	g.StateMutex.Lock()
	defer g.StateMutex.Unlock()
	g.NextEntityID++
	return g.NextEntityID
}
```

---

### 2. Inizializzazione delle Mappe RTS
Sovrascrivi **`Backend/game/init.go`** per allocare le mappe dei dati di gioco all'avvio del server:

```go
package game

import (
	"backend/models"
)

func SetupGame() *models.Game {
	// Inizializziamo una griglia 100x100 per accogliere i vari settori a spirale dei giocatori
	gameMap := models.NewMap(100, 100)

	gameState := &models.Game{
		WorldMap:   gameMap,
		Users:      make([]*models.User, 0),
		Players:    make(map[uint32]*models.Player),
		Villagers:  make(map[uint32]*models.Villager),
		Buildings:  make(map[uint32]*models.Building),
		Resources:  make(map[uint32]*models.Resource),
		SectorSize: 20,
	}

	// Popola la mappa con le risorse naturali all'avvio
	SeedEntities(gameState)

	return gameState
}
```

---

### 3. Generazione delle Risorse sulla Griglia
Sovrascrivi **`Backend/game/world.go`** per istanziare oggetti `models.Resource` reali anziché entità astratte:

```go
package game

import (
	"math/rand"
	"time"

	"backend/models"
)

func SeedEntities(gameState *models.Game) {
	m := gameState.WorldMap
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	for y := 0; y < m.Height; y++ {
		for x := 0; x < m.Width; x++ {
			tile, err := m.GetTile(x, y)
			if err != nil || tile.EntityID != 0 {
				continue
			}

			if rng.Float32() < 0.15 {
				rID := gameState.GenerateUniqueID()
				res := models.NewResource(rID, models.Tree, x, y)
				gameState.Resources[rID] = res
				m.OccupyTile(x, y, rID, "tree", false)
			} else if rng.Float32() < 0.05 {
				rID := gameState.GenerateUniqueID()
				res := models.NewResource(rID, models.Stone, x, y)
				gameState.Resources[rID] = res
				m.OccupyTile(x, y, rID, "stone", false)
			}
		}
	}
}
```

---

### 4. Spawn del Giocatore (Town Center e 4 Lavoratori)
Sovrascrivi **`Backend/game/spawn.go`** per ripristinare lo spawn a spirale con TC e i 4 villici (2 maschi e 2 femmine) correttamente distanziati:

```go
package game

import (
	"fmt"

	"backend/models"
)

func SpawnPlayer(gameState *models.Game) (*models.User, error) {
	gameState.StateMutex.Lock()
	defer gameState.StateMutex.Unlock()

	gameState.NextID++
	userID := uint32(gameState.NextID)

	playerIndex := len(gameState.Players)
	offset := models.GetSpiralSector(playerIndex)

	mapCenterX := gameState.WorldMap.Width / 2
	mapCenterY := gameState.WorldMap.Height / 2

	secX := mapCenterX + (offset.X * gameState.SectorSize) - (gameState.SectorSize / 2)
	secY := mapCenterY + (offset.Y * gameState.SectorSize) - (gameState.SectorSize / 2)

	p := &models.Player{
		ID:      userID,
		Name:    fmt.Sprintf("Player_%d", userID),
		Wood:    200,
		Food:    200,
		Gold:    100,
		Stone:   0,
		SectorX: secX,
		SectorY: secY,
	}
	gameState.Players[userID] = p

	spawnInitialSectorEntities(gameState, p)

	newUser := &models.User{
		ID:       int(userID),
		Username: p.Name,
		X:        p.SectorX + (gameState.SectorSize / 2),
		Y:        p.SectorY + (gameState.SectorSize / 2),
		CastleX:  p.SectorX + (gameState.SectorSize / 2) - 1,
		CastleY:  p.SectorY + (gameState.SectorSize / 2) - 1,
		Wallet: models.Resources{
			Wood:  p.Wood,
			Stone: p.Stone,
			Gold:  p.Gold,
		},
		Send: make(chan models.ServerResponse, 256),
	}

	gameState.Users = append(gameState.Users, newUser)
	return newUser, nil
}

func spawnInitialSectorEntities(gameState *models.Game, p *models.Player) {
	tcX := p.SectorX + (gameState.SectorSize / 2) - 1
	tcY := p.SectorY + (gameState.SectorSize / 2) - 1

	tcID := gameState.GenerateUniqueID()
	tc := models.NewBuilding(tcID, p.ID, models.TownCenter, tcX, tcY)
	gameState.Buildings[tcID] = tc

	for dx := 0; dx < tc.Width; dx++ {
		for dy := 0; dy < tc.Height; dy++ {
			gameState.WorldMap.OccupyTile(tcX+dx, tcY+dy, tcID, "town_center", false)
		}
	}

	villagerOffsets := [][2]float32{
		{-1.5, -1.5}, {3.5, -1.5}, {-1.5, 3.5}, {3.5, 3.5},
	}
	genders := []models.Gender{models.GenderMale, models.GenderFemale, models.GenderMale, models.GenderFemale}

	for i, off := range villagerOffsets {
		vID := gameState.GenerateUniqueID()
		vx := float32(tcX) + off[0]
		vy := float32(tcY) + off[1]

		v := models.NewVillager(vID, p.ID, vx, vy, genders[i])
		gameState.Villagers[vID] = v
		gameState.WorldMap.OccupyTile(int(vx), int(vy), vID, "villager", true)
	}

	resourceCoordinates := [][2]int{
		{tcX - 3, tcY - 3}, {tcX - 4, tcY - 3},
		{tcX + 5, tcY + 4}, {tcX + 5, tcY + 3},
	}
	for _, coord := range resourceCoordinates {
		rID := gameState.GenerateUniqueID()
		res := models.NewResource(rID, models.Tree, coord[0], coord[1])
		gameState.Resources[rID] = res
		gameState.WorldMap.OccupyTile(coord[0], coord[1], rID, "tree", false)
	}
}
```

---

### 5. Estrazione Dati per il Client
Sovrascrivi **`Backend/rendering/utils.go`** per impacchettare velocemente le entità reali presenti nelle mappe dello stato:

```go
package rendering

import (
	"backend/models"
)

func ExtractEntitiesForRenderer(gameState *models.Game) []models.EntityNetwork {
	out := make([]models.EntityNetwork, 0)

	// Estrai i Villici
	for _, v := range gameState.Villagers {
		out = append(out, models.EntityNetwork{
			ID:           v.ID,
			OwnerID:      v.OwnerID,
			Type:         "villager",
			State:        string(v.State),
			CurrentX:     v.X,
			CurrentY:     v.Y,
			TargetX:      v.TargetX,
			TargetY:      v.TargetY,
			Speed:        v.Speed,
			Health:       v.Health,
			CarryingType: string(v.CarryingType),
			CarryingQty:  v.CarryingQty,
			MaxCarrying:  v.MaxCarrying,
			Gender:       string(v.Gender),
		})
	}

	// Estrai gli Edifici
	for _, b := range gameState.Buildings {
		out = append(out, models.EntityNetwork{
			ID:       b.ID,
			OwnerID:  b.OwnerID,
			Type:     string(b.Type),
			State:    "completed",
			CurrentX: float32(b.X),
			CurrentY: float32(b.Y),
			TargetX:  b.X,
			TargetY:  b.Y,
			Health:   b.Health,
		})
	}

	// Estrai le Risorse
	for _, r := range gameState.Resources {
		out = append(out, models.EntityNetwork{
			ID:       r.ID,
			OwnerID:  0,
			Type:     string(r.Type),
			State:    "intact",
			CurrentX: float32(r.X),
			CurrentY: float32(r.Y),
			TargetX:  r.X,
			TargetY:  r.Y,
			Health:   r.Amount,
		})
	}

	return out
}
```

---

### 6. Attivazione del Ciclo Fisico e di Rete
Sovrascrivi **`Backend/game/loop.go`** per calcolare lo spostamento e la raccolta delle risorse ad ogni tick logico prima di inviare lo stato al client:

```go
package game

import (
	"backend/commands"
	"backend/models"
	"backend/rendering"
	"log"
	"time"
)

func RunGameLoop(gameState *models.Game) {
	tickRate := 100 * time.Millisecond
	ticker := time.NewTicker(tickRate)
	defer ticker.Stop()

	log.Println("Game loop avviato.")

	for range ticker.C {
		gameState.StateMutex.Lock()
		
		// 1. Esegui la fisica logica ad ogni tick
		for _, v := range gameState.Villagers {
			commands.UpdateVillagerMovement(gameState, v)
			commands.UpdateVillagerGathering(gameState, v)
		}
		
		gameState.Tick++
		
		// Estrai lo stato aggiornato
		entities := rendering.ExtractEntitiesForRenderer(gameState)
		gameState.StateMutex.Unlock()

		payload := map[string]any{
			"tick":     gameState.Tick,
			"entities": entities,
		}

		// Invia gli aggiornamenti a tutti i client connessi
		for _, user := range gameState.Users {
			user.Send <- models.ServerResponse{
				Type:    "GAME_TICK",
				Payload: payload,
			}

			// Invia l'aggiornamento personalizzato delle risorse nell'HUD di gioco
			gameState.StateMutex.RLock()
			player, exists := gameState.Players[uint32(user.ID)]
			gameState.StateMutex.RUnlock()
			
			if exists {
				user.Send <- models.ServerResponse{
					Type: "RESOURCES_UPDATE",
					Payload: map[string]any{
						"wood":  player.Wood,
						"food":  player.Food,
						"gold":  player.Gold,
						"stone": player.Stone,
					},
				}
			}
		}
	}
}
```

---

### 7. Ripristino del Router WebSocket (C2S)
Sovrascrivi **`Backend/network/router.go`** per agganciare le chiamate reali del client TypeScript (`MOVE`, `HARVEST`, `BUILD`):

```go
package network

import (
	"encoding/json"
	"log"

	"backend/commands"
	"backend/models"

	"github.com/gorilla/websocket"
)

func HandleCommands(gameState *models.Game, conn *websocket.Conn, user *models.User) {
	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			break
		}

		var env Envelope
		if err := json.Unmarshal(message, &env); err != nil {
			log.Printf("Messaggio WebSocket non valido: %v", err)
			continue
		}

		payloadBytes, err := json.Marshal(env.Payload)
		if err != nil {
			continue
		}

		gameState.StateMutex.Lock()

		switch env.Type {
		case "MOVE":
			var moveData MovePayload
			if err := json.Unmarshal(payloadBytes, &moveData); err == nil {
				for _, unitID := range moveData.UnitIDs {
					commands.OrderUnitMove(gameState, unitID, moveData.TargetX, moveData.TargetY)
				}
			}

		case "HARVEST":
			var harvestData HarvestPayload
			if err := json.Unmarshal(payloadBytes, &harvestData); err == nil {
				commands.OrderUnitHarvest(gameState, harvestData.UnitIDs, harvestData.TargetID)
			}

		case "BUILD":
			var buildData BuildPayload
			if err := json.Unmarshal(payloadBytes, &buildData); err == nil {
				commands.OrderUnitBuild(gameState, uint32(user.ID), buildData.BuildingType, buildData.TileX, buildData.TileY)
			}
		}

		gameState.StateMutex.Unlock()
	}
}
```

---

### 8. Creazione del Modulo Ordini Mancante
Crea un file vuoto in **`Backend/commands/orders.go`** e incolla l'implementazione dei comandi logici:

```go
package commands

import (
	"math"

	"backend/ai"
	"backend/debug"
	"backend/models"
)

func OrderUnitMove(gameState *models.Game, unitID uint32, targetX, targetY int) {
	v, ok := gameState.Villagers[unitID]
	if !ok {
		return
	}

	v.TargetResourceID = 0
	v.TargetStorageID = 0

	var targetBuilding *models.Building
	for _, b := range gameState.Buildings {
		if b.OwnerID == v.OwnerID && (b.Type == "town_center" || b.Type == "storage") {
			if targetX >= b.X && targetX < b.X+b.Width && targetY >= b.Y && targetY < b.Y+b.Height {
				targetBuilding = b
				break
			}
		}
	}

	if targetBuilding != nil && v.CarryingQty > 0 {
		adjX, adjY, found := FindAdjacentWalkableBuildingTile(gameState, int(math.Round(float64(v.X))), int(math.Round(float64(v.Y))), targetBuilding)
		if found {
			start := models.Point{X: int(math.Round(float64(v.X))), Y: int(math.Round(float64(v.Y)))}
			end := models.Point{X: adjX, Y: adjY}
			path := ai.FindPath(gameState.WorldMap, start, end)
			if len(path) > 0 {
				v.Path = path
				v.State = "moving"
				v.TargetStorageID = targetBuilding.ID
				debug.Debug("Unità %d inviata manualmente a scaricare le risorse presso l'edificio %d", unitID, targetBuilding.ID)
				return
			}
		}
	}

	startX := int(math.Round(float64(v.X)))
	startY := int(math.Round(float64(v.Y)))

	start := models.Point{X: startX, Y: startY}
	end := models.Point{X: targetX, Y: targetY}

	path := ai.FindPath(gameState.WorldMap, start, end)
	if len(path) > 0 {
		v.Path = path
		v.State = "moving"
		debug.Debug("Unità %d in viaggio verso (%d, %d)", unitID, targetX, targetY)
	}
}

func OrderUnitHarvest(gameState *models.Game, unitIDs []uint32, resourceID uint32) {
	res, exists := gameState.Resources[resourceID]
	if !exists {
		return
	}

	for _, id := range unitIDs {
		v, ok := gameState.Villagers[id]
		if !ok {
			continue
		}
		v.TargetResourceID = resourceID
		v.CarryingType = res.Type
		v.TargetStorageID = 0

		startX := int(math.Round(float64(v.X)))
		startY := int(math.Round(float64(v.Y)))

		adjX, adjY, found := FindAdjacentWalkableTile(gameState, startX, startY, res.X, res.Y)
		if !found {
			v.State = "idle"
			continue
		}

		start := models.Point{X: startX, Y: startY}
		end := models.Point{X: adjX, Y: adjY}

		path := ai.FindPath(gameState.WorldMap, start, end)
		if len(path) > 0 {
			v.Path = path
			v.State = "moving"
		} else {
			dx := float64(res.X) - float64(v.X)
			dy := float64(res.Y) - float64(v.Y)
			dist := math.Sqrt(dx*dx + dy*dy)
			if dist <= 1.5 {
				v.State = "gathering"
			} else {
				v.State = "idle"
			}
		}
	}
}

func OrderUnitBuild(gameState *models.Game, playerID uint32, buildingType string, tileX, tileY int) {
	p, exists := gameState.Players[playerID]
	if !exists {
		return
	}

	cost := getBuildingCost(buildingType)
	if cost == -1 {
		return
	}

	if p.Wood < cost {
		debug.Error("Risorse insufficienti per edificare %s. Richiesto: %d, Disponibile: %d", buildingType, cost, p.Wood)
		return
	}

	width, height := 2, 2
	if !isAreaBuildable(gameState, tileX, tileY, width, height) {
		return
	}

	p.Wood -= cost
	instantiateBuilding(gameState, playerID, buildingType, tileX, tileY, width, height, p.Wood)
}

func getBuildingCost(buildingType string) int {
	switch buildingType {
	case "house":
		return 30
	case "storage":
		return 100
	default:
		return -1
	}
}

func isAreaBuildable(gameState *models.Game, tileX, tileY, width, height int) bool {
	for dx := 0; dx < width; dx++ {
		for dy := 0; dy < height; dy++ {
			tile, err := gameState.WorldMap.GetTile(tileX+dx, tileY+dy)
			if err != nil || !tile.Walkable {
				debug.Error("Posizione di costruzione ostruita o fuori mappa a (%d, %d)", tileX+dx, tileY+dy)
				return false
			}
		}
	}
	return true
}

func instantiateBuilding(gameState *models.Game, playerID uint32, buildingType string, tileX, tileY, width, height, remainingWood int) {
	bID := gameState.GenerateUniqueID()
	b := models.NewBuilding(bID, playerID, models.BuildingType(buildingType), tileX, tileY)
	gameState.Buildings[bID] = b

	for dx := 0; dx < width; dx++ {
		for dy := 0; dy < height; dy++ {
			gameState.WorldMap.OccupyTile(tileX+dx, tileY+dy, bID, buildingType, false)
		}
	}

	debug.Info("Edificato con successo %s ID %d a (%d, %d). Risorse rimanenti Legno: %d", buildingType, bID, tileX, tileY, remainingWood)
}
```

---

### 9. Allineamento dei File Fisici Esistenti
Modifica i file fisici esistenti in `Backend/commands/` affinché leggano da `models.Game` (non più dal vecchio ed eliminato `commands.GameState`).

#### A. Sovrascrivi **`Backend/commands/movement.go`**:
```go
package commands

import (
	"math"

	"backend/models"
)

func UpdateVillagerMovement(gameState *models.Game, v *models.Villager) {
	if v.State != "moving" || len(v.Path) == 0 {
		return
	}

	targetNode := v.Path[0]
	targetX := float32(targetNode.X)
	targetY := float32(targetNode.Y)

	dx := targetX - v.X
	dy := targetY - v.Y
	distance := float32(math.Sqrt(float64(dx*dx + dy*dy)))

	stepX, stepY := calculateMovementStep(dx, dy, distance, v.Speed)

	v.X = applyMovementAxis(v.X, targetX, dx, stepX)
	v.Y = applyMovementAxis(v.Y, targetY, dy, stepY)

	if v.X == targetX && v.Y == targetY {
		handleNodeArrival(gameState, v, targetX, targetY)
	}
}

func calculateMovementStep(dx, dy, distance, speed float32) (float32, float32) {
	if distance <= 0 {
		return 0, 0
	}
	return (dx / distance) * speed, (dy / distance) * speed
}

func applyMovementAxis(current, target, delta, step float32) float32 {
	if abs(delta) <= abs(step) {
		return target
	}
	return current + step
}

func handleNodeArrival(gameState *models.Game, v *models.Villager, targetX, targetY float32) {
	gameState.WorldMap.FreeTile(v.TargetX, v.TargetY)
	v.TargetX = int(targetX)
	v.TargetY = int(targetY)
	gameState.WorldMap.OccupyTile(v.TargetX, v.TargetY, v.ID, "villager", true)
	v.Path = v.Path[1:]

	if len(v.Path) == 0 {
		transitionAfterMovement(gameState, v)
	}
}

func transitionAfterMovement(gameState *models.Game, v *models.Villager) {
	if v.TargetStorageID != 0 {
		DepositResources(gameState, v)
	} else if v.TargetResourceID != 0 {
		v.State = "gathering"
	} else {
		v.State = "idle"
	}
}

func abs(f float32) float32 {
	if f < 0 {
		return -f
	}
	return f
}
```

#### B. Sovrascrivi **`Backend/commands/gathering.go`**:
```go
package commands

import (
	"math"

	"backend/ai"
	"backend/debug"
	"backend/models"
)

func UpdateVillagerGathering(gameState *models.Game, v *models.Villager) {
	if v.State != "gathering" || v.TargetResourceID == 0 {
		return
	}

	if v.CarryingQty >= v.MaxCarrying {
		routeToNearestStorage(gameState, v)
		return
	}

	res, exists := gameState.Resources[v.TargetResourceID]
	if !exists || res.Amount <= 0 {
		v.TargetResourceID = 0
		v.State = "idle"
		return
	}

	dx := float64(res.X) - float64(v.X)
	dy := float64(res.Y) - float64(v.Y)
	dist := math.Sqrt(dx*dx + dy*dy)

	if dist > 1.5 {
		pathfindToAdjacentResource(gameState, v, res.X, res.Y)
		return
	}

	v.GatherTick++
	if v.GatherTick >= 10 {
		executeHarvest(gameState, v, res)
	}
}

func pathfindToAdjacentResource(gameState *models.Game, v *models.Villager, rx, ry int) {
	adjX, adjY, found := FindAdjacentWalkableTile(gameState, int(math.Round(float64(v.X))), int(math.Round(float64(v.Y))), rx, ry)
	if found {
		start := models.Point{X: int(math.Round(float64(v.X))), Y: int(math.Round(float64(v.Y)))}
		end := models.Point{X: adjX, Y: adjY}
		path := ai.FindPath(gameState.WorldMap, start, end)
		if len(path) > 0 {
			v.Path = path
			v.State = "moving"
		}
	}
}

func executeHarvest(gameState *models.Game, v *models.Villager, res *models.Resource) {
	v.GatherTick = 0
	v.CarryingQty++
	res.Amount--

	if res.Amount <= 0 {
		delete(gameState.Resources, v.TargetResourceID)
		gameState.WorldMap.FreeTile(res.X, res.Y)
		v.TargetResourceID = 0
	}

	if v.CarryingQty >= v.MaxCarrying {
		routeToNearestStorage(gameState, v)
	}
}

func routeToNearestStorage(gameState *models.Game, v *models.Villager) {
	b, found := FindNearestStorage(gameState, v.X, v.Y, v.OwnerID)
	if !found {
		v.State = "idle"
		return
	}

	dx := float64(b.X) - float64(v.X)
	dy := float64(b.Y) - float64(v.Y)
	dist := math.Sqrt(dx*dx + dy*dy)

	if dist <= 2.5 {
		DepositResources(gameState, v)
		return
	}

	pathfindToBuilding(gameState, v, b)
}

func pathfindToBuilding(gameState *models.Game, v *models.Villager, b *models.Building) {
	adjX, adjY, foundAdj := FindAdjacentWalkableBuildingTile(gameState, int(math.Round(float64(v.X))), int(math.Round(float64(v.Y))), b)
	if foundAdj {
		start := models.Point{X: int(math.Round(float64(v.X))), Y: int(math.Round(float64(v.Y)))}
		end := models.Point{X: adjX, Y: adjY}
		path := ai.FindPath(gameState.WorldMap, start, end)
		if len(path) > 0 {
			v.Path = path
			v.State = "moving"
			v.TargetStorageID = b.ID
			return
		}
	}
	v.State = "idle"
}

func DepositResources(gameState *models.Game, v *models.Villager) {
	player, exists := gameState.Players[v.OwnerID]
	if exists {
		addResourcesToPlayer(player, v)
	}

	v.CarryingQty = 0
	v.TargetStorageID = 0

	resumeHarvestingOrIdle(gameState, v)
}

func addResourcesToPlayer(player *models.Player, v *models.Villager) {
	switch v.CarryingType {
	case "tree":
		player.Wood += v.CarryingQty
	case "gold":
		player.Gold += v.CarryingQty
	case "stone":
		player.Stone += v.CarryingQty
	}
	debug.Info("Giocatore %d: scaricata risorsa %s. Tot Legno: %d", v.OwnerID, v.CarryingType, player.Wood)
}

func resumeHarvestingOrIdle(gameState *models.Game, v *models.Villager) {
	if v.TargetResourceID != 0 {
		res, exists := gameState.Resources[v.TargetResourceID]
		if exists && res.Amount > 0 {
			adjX, adjY, found := FindAdjacentWalkableTile(gameState, int(math.Round(float64(v.X))), int(math.Round(float64(v.Y))), res.X, res.Y)
			if found {
				start := models.Point{X: int(math.Round(float64(v.X))), Y: int(math.Round(float64(v.Y)))}
				end := models.Point{X: adjX, Y: adjY}
				path := ai.FindPath(gameState.WorldMap, start, end)
				if len(path) > 0 {
					v.Path = path
					v.State = "moving"
					return
				}
			}
		}
		v.TargetResourceID = 0
	}
	v.State = "idle"
}
```

#### C. Sovrascrivi **`Backend/commands/spatial_queries.go`**:
```go
package commands

import (
	"math"

	"backend/models"
)

func FindNearestStorage(gameState *models.Game, vx, vy float32, ownerID uint32) (*models.Building, bool) {
	var bestBuilding *models.Building
	bestDist := math.MaxFloat64

	for _, b := range gameState.Buildings {
		if b.OwnerID == ownerID && (b.Type == "town_center" || b.Type == "storage") {
			centerX := float64(b.X) + float64(b.Width)/2.0
			centerY := float64(b.Y) + float64(b.Height)/2.0

			dx := centerX - float64(vx)
			dy := centerY - float64(vy)
			dist := math.Sqrt(dx*dx + dy*dy)

			if dist < bestDist {
				bestDist = dist
				bestBuilding = b
			}
		}
	}

	if bestBuilding != nil {
		return bestBuilding, true
	}
	return nil, false
}

func FindAdjacentWalkableTile(gameState *models.Game, startX, startY, targetX, targetY int) (int, int, bool) {
	dirs := [][2]int{
		{0, 1}, {1, 0}, {0, -1}, {-1, 0},
		{1, 1}, {1, -1}, {-1, 1}, {-1, -1},
	}

	bestX, bestY := -1, -1
	bestDist := math.MaxFloat64
	found := false

	for _, d := range dirs {
		nx, ny := targetX+d[0], targetY+d[1]
		tile, err := gameState.WorldMap.GetTile(nx, ny)
		if err == nil && tile.Walkable {
			dx := float64(nx - startX)
			dy := float64(ny - startY)
			dist := dx*dx + dy*dy
			if dist < bestDist {
				bestDist = dist
				bestX = nx
				bestY = ny
				found = true
			}
		}
	}
	return bestX, bestY, found
}

func FindAdjacentWalkableBuildingTile(gameState *models.Game, startX, startY int, b *models.Building) (int, int, bool) {
	bestX, bestY := -1, -1
	bestDist := math.MaxFloat64
	found := false

	for x := b.X - 1; x <= b.X+b.Width; x++ {
		for y := b.Y - 1; y <= b.Y+b.Height; y++ {
			if x == b.X-1 || x == b.X+b.Width || y == b.Y-1 || y == b.Y+b.Height {
				tile, err := gameState.WorldMap.GetTile(x, y)
				if err == nil && tile.Walkable {
					dx := float64(x - startX)
					dy := float64(y - startY)
					dist := dx*dx + dy*dy
					if dist < bestDist {
						bestDist = dist
						bestX = x
						bestY = y
						found = true
					}
				}
			}
		}
	}
	return bestX, bestY, found
}
```

---

### 10. Pulizia dei File Inutilizzati
I file **`Backend/commands/state.go`** e **`Backend/commands/gameloop.go`** sono ora ridondanti e causano errori di compilazione (per via della duplicazione del tipo `GameState`). 
* **Eliminali del tutto** dal file system del server.

---

### Risultato Finale
Con queste modifiche:
1. I dati di connessione e i dati RTS sono di nuovo uniti sotto un unico modello (`models.Game`).
2. Lo spawn genera la tua configurazione a spirale nativa con TC e villici.
3. Il ciclo di gioco calcola la fisica logica (spostamento, depositi, raccolta automatica) ad ogni ciclo di tick.
4. I messaggi inviati dal tuo client TypeScript vengono intercettati dal router e convertiti nei comandi di movimento e raccolta.
