/*
 * Gestisce la fisica dello spostamento logico dei villici sulla griglia bidimensionale.
 * Calcola i vettori di movimento asse per asse a partire dalla velocità dell'unità,
 * si occupa dell'aggiornamento dello stato delle tile e gestisce la transizione di stato all'arrivo.
 */

package commands

import (
	"math"

	"backend/models"
)

func (gl *GameLoop) updateVillagerMovement(v *models.Villager) {
	if v.State != "moving" || len(v.Path) == 0 {
		return
	}

	targetNode := v.Path[0]
	targetX := float32(targetNode.X)
	targetY := float32(targetNode.Y)

	dx := targetX - v.X
	dy := targetY - v.Y
	distance := float32(math.Sqrt(float64(dx*dx + dy*dy)))

	stepX, stepY := gl.calculateMovementStep(dx, dy, distance, v.Speed)

	v.X = gl.applyMovementAxis(v.X, targetX, dx, stepX)
	v.Y = gl.applyMovementAxis(v.Y, targetY, dy, stepY)

	if v.X == targetX && v.Y == targetY {
		gl.handleNodeArrival(v, targetX, targetY)
	}
}

func (gl *GameLoop) calculateMovementStep(dx, dy, distance, speed float32) (float32, float32) {
	if distance <= 0 {
		return 0, 0
	}
	return (dx / distance) * speed, (dy / distance) * speed
}

func (gl *GameLoop) applyMovementAxis(current, target, delta, step float32) float32 {
	if abs(delta) <= abs(step) {
		return target
	}
	return current + step
}

func (gl *GameLoop) handleNodeArrival(v *models.Villager, targetX, targetY float32) {
	gl.state.Grid.FreeTile(v.TargetX, v.TargetY)
	v.TargetX = int(targetX)
	v.TargetY = int(targetY)
	gl.state.Grid.OccupyTile(v.TargetX, v.TargetY, v.ID, "unit", true)
	v.Path = v.Path[1:]

	if len(v.Path) == 0 {
		gl.transitionAfterMovement(v)
	}
}

func (gl *GameLoop) transitionAfterMovement(v *models.Villager) {
	if v.TargetStorageID != 0 {
		gl.depositResources(v)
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
