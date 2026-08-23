package game

import (
	"backend/models"
)

func SetupGame() *models.Game {

	//////////////////////////
	// Initialize a new map
	//////////////////////////
	gameMap := models.NewMap(20, 20)

	// 2. Initialize the Game struct first so 'gameState' exists
	gameState := &models.Game{
		WorldMap: gameMap,
		Users:    make([]*models.User, 0),
	}

	// 3. Now pass the initialized gameState to seed environmental entities
	SeedEntities(gameState)

	return (gameState)
}
