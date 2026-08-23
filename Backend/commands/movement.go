package commands

import (
	"math"

	"backend/models"
)

func UpdateVillagerMovement(gameState *models.Game, v *models.Villager) {
	if v.State != "moving" || len(v.Path) == 0 {
		return
	}

	targetNode := v.Path[0]
	targetX := float32(targetNode.X)
	targetY := float32(targetNode.Y)

	dx := targetX - v.X
	dy := targetY - v.Y
	distance := float32(math.Sqrt(float64(dx*dx + dy*dy)))

	stepX, stepY := calculateMovementStep(dx, dy, distance, v.Speed)

	v.X = applyMovementAxis(v.X, targetX, dx, stepX)
	v.Y = applyMovementAxis(v.Y, targetY, dy, stepY)

	if v.X == targetX && v.Y == targetY {
		handleNodeArrival(gameState, v, targetX, targetY)
	}
}

func calculateMovementStep(dx, dy, distance, speed float32) (float32, float32) {
	if distance <= 0 {
		return 0, 0
	}
	return (dx / distance) * speed, (dy / distance) * speed
}

func applyMovementAxis(current, target, delta, step float32) float32 {
	if abs(delta) <= abs(step) {
		return target
	}
	return current + step
}

func handleNodeArrival(gameState *models.Game, v *models.Villager, targetX, targetY float32) {
	gameState.WorldMap.FreeTile(v.TargetX, v.TargetY)
	v.TargetX = int(targetX)
	v.TargetY = int(targetY)
	gameState.WorldMap.OccupyTile(v.TargetX, v.TargetY, v.ID, "villager", true)
	v.Path = v.Path[1:]

	if len(v.Path) == 0 {
		transitionAfterMovement(gameState, v)
	}
}

func transitionAfterMovement(gameState *models.Game, v *models.Villager) {
	if v.TargetStorageID != 0 {
		DepositResources(gameState, v)
	} else if v.TargetResourceID != 0 {
		v.State = "gathering"
	} else {
		v.State = "idle"
	}
}

func abs(f float32) float32 {
	if f < 0 {
		return -f
	}
	return f
}