package commands

import "backend/models"

// HandleStats securely reads the user's wallet and sends the data back.
func HandleStats(gameState *models.Game, user *models.User) {
	gameState.StateMutex.Lock()
	stats := user.Wallet
	gameState.StateMutex.Unlock()

	user.Send <- models.ServerResponse{
		Type:    "stats",
		Payload: stats,
	}
}
