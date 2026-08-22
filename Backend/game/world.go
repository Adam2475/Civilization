package game

import (
	"math/rand"
	"time"

	"backend/models"
)

// SeedEntities populates the map with trees and rocks using the centralized Entity ID tracker.
func SeedEntities(gameState *models.Game) {
	m := gameState.WorldMap
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	for y := 0; y < m.Height; y++ {
		for x := 0; x < m.Width; x++ {
			// Skip if tile is already occupied
			if m.Tiles[y][x].Entity != nil {
				continue
			}

			if rng.Float32() < 0.15 {
				gameState.NextEntityID++
				m.Tiles[y][x].Entity = &models.Entity{
					ID:             gameState.NextEntityID, // Sequential Entity ID
					Type:           models.TypeTree,
					ResourceAmount: rng.Intn(40) + 10,
				}
			} else if rng.Float32() < 0.05 {
				gameState.NextEntityID++
				m.Tiles[y][x].Entity = &models.Entity{
					ID:             gameState.NextEntityID, // Sequential Entity ID
					Type:           models.TypeRock,
					ResourceAmount: rng.Intn(90) + 10,
				}
			}
		}
	}
}
