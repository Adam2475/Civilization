package game

import (
	"backend/models"
	"backend/rendering"
	"log"
	"time"
)

// RunGameLoop gestisce il ciclo principale di gioco a tick rate costante
func RunGameLoop(gameState *models.Game) {
	tickRate := 100 * time.Millisecond
	ticker := time.NewTicker(tickRate)
	defer ticker.Stop()

	log.Println("Game loop avviato.")

	for range ticker.C {
		gameState.Tick++

		// Creiamo il payload con lo stato attuale del tick e delle entità
		payload := map[string]any{
			"tick": gameState.Tick,
			"map": map[string]any{
				"width":  gameState.WorldMap.Width,
				"height": gameState.WorldMap.Height,
			},
			"entities": rendering.ExtractEntitiesForRenderer(gameState),
		}

		// Inviamo il GAME_TICK a tutti gli utenti connessi (usando correttamente la variabile payload)
		for _, user := range gameState.Users {
			user.Send <- models.ServerResponse{
				Type:    "GAME_TICK",
				Payload: payload,
			}
		}

		/////////////////
		// UPDATE PHASE
		/////////////////
		// game.Update(gameState)
	}
}
