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

	// Trova il centro della mappa per allineare la spirale dei settori
	mapCenterX := gameState.WorldMap.Width / 2
	mapCenterY := gameState.WorldMap.Height / 2

	secX := mapCenterX + (offset.X * gameState.SectorSize) - (gameState.SectorSize / 2)
	secY := mapCenterY + (offset.Y * gameState.SectorSize) - (gameState.SectorSize / 2)

	// 1. Crea l'entità economica Player nello stato logico dell'RTS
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

	// 2. Spawn fisico del Town Center, dei 4 lavoratori iniziali e risorse locali nel settore
	spawnInitialSectorEntities(gameState, p)

	// 3. Crea la sessione di connessione del client agganciata
	newUser := &models.User{
		ID:       int(userID),
		Username: p.Name,
		X:        secX + (gameState.SectorSize / 2),
		Y:        secY + (gameState.SectorSize / 2),
		CastleX:  secX + (gameState.SectorSize / 2) - 1,
		CastleY:  secY + (gameState.SectorSize / 2) - 1,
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
	// Posiziona il Centro Città (TC) al centro del settore
	tcX := p.SectorX + (gameState.SectorSize / 2) - 1
	tcY := p.SectorY + (gameState.SectorSize / 2) - 1

	tcID := gameState.GenerateUniqueID()
	tc := models.NewBuilding(tcID, p.ID, models.TownCenter, tcX, tcY)
	gameState.Buildings[tcID] = tc

	// Registra l'ingombro del TC (3x3) sulla griglia di navigazione
	for dx := 0; dx < tc.Width; dx++ {
		for dy := 0; dy < tc.Height; dy++ {
			gameState.WorldMap.OccupyTile(tcX+dx, tcY+dy, tcID, "town_center", false)
		}
	}

	// Spawn di 4 Villager attorno al TC (2 maschi e 2 femmine)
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

	// Generazione di risorse protette all'interno del settore del giocatore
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