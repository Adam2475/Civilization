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
	StateMutex   sync.RWMutex // Sostituito con RWMutex per supportare letture/scritture concorrenti sicure
	WorldMap     *Map
	Users        []*User
	
	// Mappe di simulazione dello stato RTS reali
	Players      map[uint32]*Player
	Villagers    map[uint32]*Villager
	Buildings    map[uint32]*Building
	Resources    map[uint32]*Resource

	NextID       int
	NextEntityID uint32 // Allineato al tipo corretto usato per generare ID entità
	Tick         int
	SectorSize   int
}

func (g *Game) GenerateUniqueID() uint32 {
	g.StateMutex.Lock()
	defer g.StateMutex.Unlock()
	g.NextEntityID++
	return g.NextEntityID
}