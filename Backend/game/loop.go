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
		
		// 1. Aggiorna lo stato fisico e logico di ogni villico ad ogni tick
		for _, v := range gameState.Villagers {
			commands.UpdateVillagerMovement(gameState, v)
			commands.UpdateVillagerGathering(gameState, v)
		}

		gameState.Tick++

		// Estrai lo stato delle entità per il rendering
		entities := rendering.ExtractEntitiesForRenderer(gameState)
		gameState.StateMutex.Unlock()

		payload := map[string]any{
			"tick":     gameState.Tick,
			"entities": entities,
		}

		// Invia lo stato aggiornato a tutti gli utenti attivi
		for _, user := range gameState.Users {
			user.Send <- models.ServerResponse{
				Type:    "GAME_TICK",
				Payload: payload,
			}

			// Invia l'aggiornamento economico dell'HUD di gioco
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