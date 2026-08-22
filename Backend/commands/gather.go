package commands

import (
	"fmt"

	"backend/models"
)

// HandleGather checks adjacent tiles and harvests resources if a tree or rock is found.
func HandleGather(gameState *models.Game, user *models.User) {
	gameState.StateMutex.Lock()
	defer gameState.StateMutex.Unlock()

	// Offsets to check Up, Down, Left, and Right
	directions := []struct{ dx, dy int }{
		{0, -1}, {0, 1}, {-1, 0}, {1, 0},
	}

	gatheredWood := 0
	gatheredStone := 0
	harvestPower := 10 // How much is gathered per command

	for _, d := range directions {
		nx, ny := user.X+d.dx, user.Y+d.dy

		// 1. Check if the adjacent tile is within map boundaries
		if nx >= 0 && nx < gameState.WorldMap.Width && ny >= 0 && ny < gameState.WorldMap.Height {
			cell := &gameState.WorldMap.Grid[ny][nx]

			// 2. Check if there is an entity on that tile
			if cell.Entity != nil {

				if cell.Entity.Type == models.TypeTree {
					// Don't harvest more than the tree actually has left
					actual := harvestPower
					if cell.Entity.ResourceAmount < actual {
						actual = cell.Entity.ResourceAmount
					}

					cell.Entity.ResourceAmount -= actual
					user.Wallet.Wood += actual
					gatheredWood += actual

					// Destroy the tree if it's empty
					if cell.Entity.ResourceAmount <= 0 {
						cell.Entity = nil
					}
					break // Only harvest one object per turn

				} else if cell.Entity.Type == models.TypeRock {
					actual := harvestPower
					if cell.Entity.ResourceAmount < actual {
						actual = cell.Entity.ResourceAmount
					}

					cell.Entity.ResourceAmount -= actual
					user.Wallet.Stone += actual
					gatheredStone += actual

					// Destroy the rock if it's empty
					if cell.Entity.ResourceAmount <= 0 {
						cell.Entity = nil
					}
					break // Only harvest one object per turn
				}
			}
		}
	}

	// 3. Send the result back to the player
	if gatheredWood > 0 || gatheredStone > 0 {
		msg := "Gathered: "
		if gatheredWood > 0 {
			msg += fmt.Sprintf("%d Wood ", gatheredWood)
		}
		if gatheredStone > 0 {
			msg += fmt.Sprintf("%d Stone ", gatheredStone)
		}
		user.Send <- models.ServerResponse{Type: "system", Payload: msg}
	} else {
		user.Send <- models.ServerResponse{
			Type:    "error",
			Payload: "Nothing to gather nearby. Move next to a tree [🌲] or rock [🪨].",
		}
	}
}
