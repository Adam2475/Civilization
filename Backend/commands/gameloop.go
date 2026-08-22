/*
 * Gestisce il ciclo di esecuzione principale del gioco (Game Loop).
 * Sincronizza l'avvio e l'arresto del loop temporale asincrono (tramite ticker)
 * ed esegue il coordinamento dell'aggiornamento della fisica globale ad ogni tick.
 */

package commands

import (
	"time"
)

type GameLoop struct {
	state                   *GameState
	tickRate                time.Duration
	stopChan                chan struct{}
	onTickFunc              func() // Callback per inviare gli aggiornamenti di rete
	OnPlayerResourcesUpdate func(playerID uint32, wood, food, gold, stone int)
}

func NewGameLoop(state *GameState, tickRateMs int, onTick func()) *GameLoop {
	return &GameLoop{
		state:      state,
		tickRate:   time.Duration(tickRateMs) * time.Millisecond,
		stopChan:   make(chan struct{}),
		onTickFunc: onTick,
	}
}

func (gl *GameLoop) Start() {
	ticker := time.NewTicker(gl.tickRate)
	go func() {
		for {
			select {
			case <-ticker.C:
				gl.updatePhysics()
				if gl.onTickFunc != nil {
					gl.onTickFunc()
				}
			case <-gl.stopChan:
				ticker.Stop()
				return
			}
		}
	}()
}

func (gl *GameLoop) Stop() {
	close(gl.stopChan)
}

func (gl *GameLoop) updatePhysics() {
	gl.state.mu.Lock()
	defer gl.state.mu.Unlock()

	for _, v := range gl.state.Villagers {
		// Spostamento logico delle unità
		gl.updateVillagerMovement(v)

		// Raccolta risorse
		gl.updateVillagerGathering(v)
	}
}
