package game

import (
	"math/rand"
	"time"

	"backend/models"
)

func SeedEntities(gameState *models.Game) {
	m := gameState.WorldMap
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	for y := 0; y < m.Height; y++ {
		for x := 0; x < m.Width; x++ {
			tile, err := m.GetTile(x, y)
			if err != nil || tile.EntityID != 0 {
				continue
			}

			// Distribuzione casuale delle risorse naturali
			if rng.Float32() < 0.12 {
				rID := gameState.GenerateUniqueID()
				res := models.NewResource(rID, models.Tree, x, y)
				gameState.Resources[rID] = res
				m.OccupyTile(x, y, rID, "tree", false)
			} else if rng.Float32() < 0.03 {
				rID := gameState.GenerateUniqueID()
				res := models.NewResource(rID, models.Stone, x, y)
				gameState.Resources[rID] = res
				m.OccupyTile(x, y, rID, "stone", false)
			}
		}
	}
}