package game

import "backend/models"

func DespawnPlayer(gameState *models.Game, user *models.User) {
	gameState.StateMutex.Lock()
	defer gameState.StateMutex.Unlock()

	userID := uint32(user.ID)

	// 1. Rimuovi l'utente dalla lista connessioni attive
	for i, u := range gameState.Users {
		if u.ID == user.ID {
			gameState.Users = append(gameState.Users[:i], gameState.Users[i+1:]...)
			break
		}
	}

	// 2. Elimina i lavoratori di questo giocatore e libera le loro celle
	for id, v := range gameState.Villagers {
		if v.OwnerID == userID {
			gameState.WorldMap.FreeTile(v.TargetX, v.TargetY)
			delete(gameState.Villagers, id)
		}
	}

	// 3. Elimina gli edifici e libera la griglia (vecchio castle)
	for id, b := range gameState.Buildings {
		if b.OwnerID == userID {
			for dx := 0; dx < b.Width; dx++ {
				for dy := 0; dy < b.Height; dy++ {
					gameState.WorldMap.FreeTile(b.X+dx, b.Y+dy)
				}
			}
			delete(gameState.Buildings, id)
		}
	}

	// 4. Rimuovi il record del profilo economico
	delete(gameState.Players, userID)
}