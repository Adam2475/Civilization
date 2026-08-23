package game

import (
	"backend/models"
)

func SetupGame() *models.Game {
	// Inizializza una griglia globale solida 100x100
	gameMap := models.NewMap(100, 100)

	gameState := &models.Game{
		WorldMap:   gameMap,
		Users:      make([]*models.User, 0),
		Players:    make(map[uint32]*models.Player),
		Villagers:  make(map[uint32]*models.Villager),
		Buildings:  make(map[uint32]*models.Building),
		Resources:  make(map[uint32]*models.Resource),
		SectorSize: 20, // Dimensione standard di un settore
	}

	// Genera le risorse ambientali neutre sulla mappa prima dello spawn dei giocatori
	SeedEntities(gameState)

	return gameState
}