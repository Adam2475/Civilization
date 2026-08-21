package models

import "sync"

type Game struct {
	StateMutex sync.Mutex
	WorldMap   *Map
	//Users        []*User
}
