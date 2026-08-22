package commands

import (
	"fmt"

	"backend/ai"
	"backend/models"
)

// HandleMoveVillagerTo moves a villager using pathfinding coordinates or triggers gathering.
func HandleMoveVillagerTo(gameState *models.Game, user *models.User, villagerID int, targetX, targetY int) {
	gameState.StateMutex.Lock()
	defer gameState.StateMutex.Unlock()

	// 1. Validate target tile using the external utils function
	if errMsg := ValidateTargetTile(gameState.WorldMap, targetX, targetY); errMsg != "" {
		user.Send <- models.ServerResponse{Type: "error", Payload: errMsg}
		return
	}

	// 2. Find the villager on the map grid
	foundVillager, vX, vY := FindEntityOnMap(gameState.WorldMap, models.TypeVillager, villagerID)
	if foundVillager == nil {
		user.Send <- models.ServerResponse{Type: "error", Payload: "Selected villager not found."}
		return
	}

	// 3. Security Check: Ensure the player owns this specific villager
	if foundVillager.OwnerID != user.ID {
		user.Send <- models.ServerResponse{Type: "error", Payload: "Unauthorized: You do not own this villager."}
		return
	}

	// 4. Check if the target tile contains a resource (Tree or Rock)
	targetEntity := gameState.WorldMap.Grid[targetY][targetX].Entity
	isTargetResource := targetEntity != nil && (targetEntity.Type == models.TypeTree || targetEntity.Type == models.TypeRock)

	pathTargetX, pathTargetY := targetX, targetY
	if isTargetResource {
		// Find an adjacent empty tile next to the resource to stand on
		adjacentOffsets := []struct{ dx, dy int }{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
		foundSpot := false
		for _, o := range adjacentOffsets {
			nx, ny := targetX+o.dx, targetY+o.dy
			if nx >= 0 && nx < gameState.WorldMap.Width && ny >= 0 && ny < gameState.WorldMap.Height {
				if gameState.WorldMap.Grid[ny][nx].Entity == nil || (nx == vX && ny == vY) {
					pathTargetX, pathTargetY = nx, ny
					foundSpot = true
					break
				}
			}
		}
		if !foundSpot {
			user.Send <- models.ServerResponse{Type: "error", Payload: "Resource is completely surrounded."}
			return
		}
	}

	// If already standing next to or on the resource spot, gather immediately
	if vX == pathTargetX && vY == pathTargetY && isTargetResource {
		ExecuteGather(gameState, user, targetEntity)
		return
	}

	// 5. Delegate path calculation to the AI package
	path := ai.FindPath(gameState.WorldMap, vX, vY, pathTargetX, pathTargetY)
	if len(path) == 0 {
		user.Send <- models.ServerResponse{Type: "error", Payload: "No valid path to target location."}
		return
	}

	// Take the first step along the calculated path
	nextStep := path[0]

	// Ensure the immediate next step tile is empty
	if gameState.WorldMap.Grid[nextStep.Y][nextStep.X].Entity != nil {
		user.Send <- models.ServerResponse{Type: "error", Payload: "Path is blocked."}
		return
	}

	// 6. Execute the grid move
	oldCell := &gameState.WorldMap.Grid[vY][vX]
	newCell := &gameState.WorldMap.Grid[nextStep.Y][nextStep.X]

	newCell.Entity = oldCell.Entity
	oldCell.Entity = nil

	user.Send <- models.ServerResponse{
		Type:    "system",
		Payload: fmt.Sprintf("Villager %d stepped toward target.", villagerID),
	}

	// 7. Check if after this step we are adjacent to a resource and harvest it via external utility
	CheckAndGatherAdjacent(gameState, user, nextStep.X, nextStep.Y)
}
