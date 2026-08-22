package commands

import (
	"sync"
	"sync/atomic"

	"backend/debug"
	"backend/models"
)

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

type GameState struct {
	Grid      *models.Map
	Players   map[uint32]*Player
	Villagers map[uint32]*models.Villager
	Buildings map[uint32]*models.Building
	Resources map[uint32]*models.Resource

	nextEntityID uint32
	mu           sync.RWMutex
	sectorSize   int
}

func NewGameState(width, height, sectorSize int) *GameState {
	return &GameState{
		Grid:       models.NewMap(width, height),
		Players:    make(map[uint32]*Player),
		Villagers:  make(map[uint32]*models.Villager),
		Buildings:  make(map[uint32]*models.Building),
		Resources:  make(map[uint32]*models.Resource),
		sectorSize: sectorSize,
	}
}

func (s *GameState) GenerateUniqueID() uint32 {
	return atomic.AddUint32(&s.nextEntityID, 1)
}

func (s *GameState) RLock()   { s.mu.RLock() }
func (s *GameState) RUnlock() { s.mu.RUnlock() }

// AddPlayer gestisce lo spawn iniziale di un nuovo utente a spirale
func (s *GameState) AddPlayer(playerID uint32, name string) *Player {
	s.mu.Lock()
	defer s.mu.Unlock()

	playerIndex := len(s.Players)
	offset := models.GetSpiralSector(playerIndex)

	// Calcoliamo le coordinate reali dell'angolo del settore assegnato
	// Assicuriamo che rimanga centrato rispetto alla mappa
	mapCenterX := s.Grid.Width / 2
	mapCenterY := s.Grid.Height / 2

	secX := mapCenterX + (offset.X * s.sectorSize) - (s.sectorSize / 2)
	secY := mapCenterY + (offset.Y * s.sectorSize) - (s.sectorSize / 2)

	p := &Player{
		ID:      playerID,
		Name:    name,
		Wood:    200,
		Food:    200,
		Gold:    100,
		Stone:   0,
		SectorX: secX,
		SectorY: secY,
	}
	s.Players[playerID] = p

	s.spawnInitialSectormodels(p)
	return p
}

func (s *GameState) spawnInitialSectormodels(p *Player) {
	// 1. Centro Città (TC) posizionato al centro del settore (3x3 celle)
	tcX := p.SectorX + (s.sectorSize / 2) - 1
	tcY := p.SectorY + (s.sectorSize / 2) - 1

	tcID := s.GenerateUniqueID()
	tc := models.NewBuilding(tcID, p.ID, models.TownCenter, tcX, tcY)
	s.Buildings[tcID] = tc

	// Registra occupazione celle TC
	for dx := 0; dx < tc.Width; dx++ {
		for dy := 0; dy < tc.Height; dy++ {
			s.Grid.OccupyTile(tcX+dx, tcY+dy, tcID, "building", false)
		}
	}

	// 2. Spawn di 4 Villager attorno al TC
	villagerOffsets := [][2]float32{
		{-1.5, -1.5}, {3.5, -1.5}, {-1.5, 3.5}, {3.5, 3.5},
	}
	genders := []models.Gender{models.GenderMale, models.GenderFemale, models.GenderMale, models.GenderFemale}

	for i, off := range villagerOffsets {
		vID := s.GenerateUniqueID()
		vx := float32(tcX) + off[0]
		vy := float32(tcY) + off[1]

		v := models.NewVillager(vID, p.ID, vx, vy, genders[i])
		s.Villagers[vID] = v
		s.Grid.OccupyTile(int(vx), int(vy), vID, "unit", true)
	}

	// 3. Generazione di alcune risorse locali nel settore (Alberi decorativi e di deposito)
	resourceCoordinates := [][2]int{
		{tcX - 3, tcY - 3}, {tcX - 4, tcY - 3},
		{tcX + 5, tcY + 4}, {tcX + 5, tcY + 3},
	}
	for _, coord := range resourceCoordinates {
		rID := s.GenerateUniqueID()
		res := models.NewResource(rID, models.Tree, coord[0], coord[1])
		s.Resources[rID] = res
		s.Grid.OccupyTile(coord[0], coord[1], rID, "resource", false)
	}

	debug.Info("Giocatore %s spawnato nel settore (%d, %d)", p.Name, p.SectorX, p.SectorY)
}
