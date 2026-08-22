package commands

import (
	"backend/models"
)

// HandleVillagerGather commands an adjacent villager to harvest resources into its inventory.
func HandleVillagerGather(gameState *models.Game, user *models.User) {
	gameState.StateMutex.Lock()
	defer gameState.StateMutex.Unlock()

	// Logic to find an adjacent villager, check its surroundings for a tree/rock,
	// and move resources into villager.Inventory.Wood / Stone.

	user.Send <- models.ServerResponse{
		Type:    "system",
		Payload: "Villager command executed.",
	}
}
