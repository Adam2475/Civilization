package models

import (
	// "backend/ai"
	// "backend/debug"
	// "backend/ai"
	// "backend/ai"
	"time"
)

type GameLoop struct {
	State                   *GameState
	TickRate                time.Duration
	StopChan                chan struct{}
	OnTickFunc              func() // Callback per inviare gli aggiornamenti di rete
	OnPlayerResourcesUpdate func(playerID uint32, wood, food, gold, stone int)
}
