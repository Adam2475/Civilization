package game

import "backend/models"

// DespawnPlayer removes a user from the active users list and clears their spot on the map.
func DespawnPlayer(gameState *models.Game, user *models.User) {
	gameState.StateMutex.Lock()
	defer gameState.StateMutex.Unlock()

	// 1. Remove user from array
	for i, u := range gameState.Users {
		if u.ID == user.ID {
			gameState.Users = append(gameState.Users[:i], gameState.Users[i+1:]...)
			break
		}
	}

	// Clear the Castle from the grid if it belongs to this user
	cell := &gameState.WorldMap.Tiles[user.Y][user.X]
	if cell.Entity != nil && cell.Entity.ID == user.ID && cell.Entity.Type == models.TypePlayer {
		cell.Entity = nil
	}
}
