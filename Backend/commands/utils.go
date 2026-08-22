package commands

import (
	"backend/models"
	"fmt"
)

// FindEntityOnMap scans the world grid and returns the entity, X, and Y coordinates if found.
func FindEntityOnMap(m *models.Map, entityType models.EntityType, entityID int) (*models.Entity, int, int) {
	for y := 0; y < m.Height; y++ {
		for x := 0; x < m.Width; x++ {
			cell := &m.Tiles[y][x]
			if cell.Entity != nil && cell.Entity.Type == entityType && cell.Entity.ID == entityID {
				return cell.Entity, x, y
			}
		}
	}
	return nil, -1, -1
}

// ValidateTargetTile checks if target coordinates are within map bounds and unoccupied,
// but allows targeting Trees and Rocks for gathering.
func ValidateTargetTile(m *models.Map, targetX, targetY int) string {
	if targetX < 0 || targetX >= m.Width || targetY < 0 || targetY >= m.Height {
		return "Target location out of bounds."
	}

	entity := m.Tiles[targetY][targetX].Entity
	if entity != nil {
		// Allow target if it's a gatherable resource
		if entity.Type == models.TypeTree || entity.Type == models.TypeRock {
			return ""
		}
		return "Target tile is occupied."
	}

	return ""
}

// ExecuteGather harvests resources from a target entity, updates user wallet, and clears depleted resources.
func ExecuteGather(gameState *models.Game, user *models.User, resource *models.Entity) {
	harvestAmount := 10
	if resource.ResourceAmount > 0 && resource.ResourceAmount < harvestAmount {
		harvestAmount = resource.ResourceAmount
	}

	if resource.Type == models.TypeTree {
		user.Wallet.Wood += harvestAmount
		user.Send <- models.ServerResponse{Type: "system", Payload: fmt.Sprintf("Gathered %d Wood!", harvestAmount)}
	} else if resource.Type == models.TypeRock {
		user.Wallet.Stone += harvestAmount
		user.Send <- models.ServerResponse{Type: "system", Payload: fmt.Sprintf("Gathered %d Stone!", harvestAmount)}
	}

	resource.ResourceAmount -= harvestAmount
	if resource.ResourceAmount <= 0 {
		for y := 0; y < gameState.WorldMap.Height; y++ {
			for x := 0; x < gameState.WorldMap.Width; x++ {
				if gameState.WorldMap.Tiles[y][x].Entity == resource {
					gameState.WorldMap.Tiles[y][x].Entity = nil
				}
			}
		}
	}
}

// CheckAndGatherAdjacent scans adjacent coordinates and triggers gathering if a resource is nearby.
func CheckAndGatherAdjacent(gameState *models.Game, user *models.User, vX, vY int) {
	offsets := []struct{ dx, dy int }{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	for _, o := range offsets {
		nx, ny := vX+o.dx, vY+o.dy
		if nx >= 0 && nx < gameState.WorldMap.Width && ny >= 0 && ny < gameState.WorldMap.Height {
			entity := gameState.WorldMap.Tiles[ny][nx].Entity
			if entity != nil && (entity.Type == models.TypeTree || entity.Type == models.TypeRock) {
				ExecuteGather(gameState, user, entity)
				break
			}
		}
	}
}
