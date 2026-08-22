package game

import "backend/models"

// findEmptySpots scans the map and returns a slice of all unoccupied coordinates.
func findEmptySpots(m *models.Map) []models.Point {
	var emptySpots []models.Point
	for y := 0; y < m.Height; y++ {
		for x := 0; x < m.Width; x++ {
			if m.Tiles[y][x].Entity == nil {
				emptySpots = append(emptySpots, models.Point{X: x, Y: y})
			}
		}
	}
	return emptySpots
}

// spawnInitialVillager creates a villager entity using the entity ID pool and stamps ownership.
func spawnInitialVillager(m *models.Map, castleX, castleY int, ownerID int, gameState *models.Game) {
	offsets := []models.Point{
		{X: 1, Y: 0},
		{X: -1, Y: 0},
		{X: 0, Y: 1},
		{X: 0, Y: -1},
	}

	for _, offset := range offsets {
		vX := castleX + offset.X
		vY := castleY + offset.Y

		if vX >= 0 && vX < m.Width && vY >= 0 && vY < m.Height {
			if m.Tiles[vY][vX].Entity == nil {
				// Increment independent Entity ID counter
				gameState.NextEntityID++
				m.Tiles[vY][vX].Entity = &models.Entity{
					ID:      gameState.NextEntityID, // Entity ID (e.g. #2)
					Type:    models.TypeVillager,
					OwnerID: ownerID, // Belongs to Player ID
				}
				break
			}
		}
	}
}
