package models

import "sync"

type Game struct {
	StateMutex   sync.Mutex
	WorldMap     *Map
	Users        []*User
	Villagers    []*Villager // Global registry of all active villagers
	NextID       int
	NextEntityID int
	Tick         int
}
