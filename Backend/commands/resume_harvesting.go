package commands

import (
	"backend/ai"
	"backend/debug"
	"backend/models"
	"backend/utils"
	"math"
)

func CalculateMovementStep(gl models.GameLoop, dx, dy, distance, speed float32) (float32, float32) {
	if distance <= 0 {
		return 0, 0
	}
	return (dx / distance) * speed, (dy / distance) * speed
}

func ApplyMovementAxis(current, target, delta, step float32) float32 {
	if utils.Abs(delta) <= utils.Abs(step) {
		return target
	}
	return current + step
}

func calculateMovementStep(dx, dy, distance, speed float32) (float32, float32) {
	if distance <= 0 {
		return 0, 0
	}
	return (dx / distance) * speed, (dy / distance) * speed
}

func applyMovementAxis(current, target, delta, step float32) float32 {
	if utils.Abs(delta) <= utils.Abs(step) {
		return target
	}
	return current + step
}

// In go we can attach methods to a "class" like that
func UpdateVillagerMovement(gl models.GameLoop, v *models.Villager) {
	if v.State != "moving" || len(v.Path) == 0 {
		return
	}

	targetNode := v.Path[0]
	targetX := float32(targetNode.X)
	targetY := float32(targetNode.Y)

	dx := targetX - v.X
	dy := targetY - v.Y
	distance := float32(math.Sqrt(float64(dx*dx + dy*dy)))

	stepX, stepY := CalculateMovementStep(gl, dx, dy, distance, v.Speed)

	v.X = ApplyMovementAxis(v.X, targetX, dx, stepX)
	v.Y = ApplyMovementAxis(v.Y, targetY, dy, stepY)

	if v.X == targetX && v.Y == targetY {
		HandleNodeArrival(gl, v, targetX, targetY)
	}
}

func HandleNodeArrival(gl models.GameLoop, v *models.Villager, targetX, targetY float32) {
	gl.State.Grid.FreeTile(v.TargetX, v.TargetY)
	v.TargetX = int(targetX)
	v.TargetY = int(targetY)
	gl.State.Grid.OccupyTile(v.TargetX, v.TargetY, v.ID, "unit", true)
	v.Path = v.Path[1:]

	if len(v.Path) == 0 {
		TransitionAfterMovement(gl, v)
	}
}

func UpdatePhysics(gl models.GameLoop) {
	gl.State.StateMutex.Lock()
	defer gl.State.StateMutex.Unlock()

	for _, v := range gl.State.Villagers {
		// Spostamento logico delle unità
		UpdateVillagerMovement(gl, v)

		// Raccolta risorse
		UpdateVillagerGathering(gl, v)
	}
}

func TransitionAfterMovement(gl models.GameLoop, v *models.Villager) {
	if v.TargetStorageID != 0 {
		DepositResources(gl, v)
	} else if v.TargetResourceID != 0 {
		v.State = "gathering"
	} else {
		v.State = "idle"
	}
}

func PathfindToBuilding(gl models.GameLoop, v *models.Villager, b *models.Building) {
	adjX, adjY, foundAdj := models.FindAdjacentWalkableBuildingTile(gl, int(math.Round(float64(v.X))), int(math.Round(float64(v.Y))), b)
	if foundAdj {
		start := models.Point{X: int(math.Round(float64(v.X))), Y: int(math.Round(float64(v.Y)))}
		end := models.Point{X: adjX, Y: adjY}
		path := ai.FindPath(gl.State.Grid, start, end)
		if len(path) > 0 {
			v.Path = path
			v.State = "moving"
			v.TargetStorageID = b.ID
			return
		}
	}
	v.State = "idle"
}

func AddResourcesToPlayer(gl models.GameLoop, player *models.Player, v *models.Villager) {
	switch v.CarryingType {
	case "tree":
		player.Wood += v.CarryingQty
	case "gold":
		player.Gold += v.CarryingQty
	case "stone":
		player.Stone += v.CarryingQty
	}
	debug.Info("Giocatore %d: scaricata risorsa %s. Tot Legno: %d", v.OwnerID, v.CarryingType, player.Wood)
}

func DepositResources(gl models.GameLoop, v *models.Villager) {
	player, exists := gl.State.Players[v.OwnerID]
	if exists {
		AddResourcesToPlayer(gl, player, v)
		if gl.OnPlayerResourcesUpdate != nil {
			gl.OnPlayerResourcesUpdate(v.OwnerID, player.Wood, player.Food, player.Gold, player.Stone)
		}
	}

	v.CarryingQty = 0
	v.TargetStorageID = 0

	ResumeHarvestingOrIdle(gl, v)
}

func FindNearestStorage(gl models.GameLoop, vx, vy float32, ownerID uint32) (*models.Building, bool) {
	var bestBuilding *models.Building
	bestDist := math.MaxFloat64

	for _, b := range gl.State.Buildings {
		if b.OwnerID == ownerID && (b.Type == "town_center" || b.Type == "storage") {
			centerX := float64(b.X) + float64(b.Width)/2.0
			centerY := float64(b.Y) + float64(b.Height)/2.0

			dx := centerX - float64(vx)
			dy := centerY - float64(vy)
			dist := math.Sqrt(dx*dx + dy*dy)

			if dist < bestDist {
				bestDist = dist
				bestBuilding = b
			}
		}
	}

	if bestBuilding != nil {
		return bestBuilding, true
	}
	return nil, false
}

func ExecuteHarvest(gl models.GameLoop, v *models.Villager, res *models.Resource) {
	v.GatherTick = 0
	v.CarryingQty++
	res.Amount--

	if res.Amount <= 0 {
		delete(gl.State.Resources, v.TargetResourceID)
		gl.State.Grid.FreeTile(res.X, res.Y)
		v.TargetResourceID = 0
	}

	if v.CarryingQty >= v.MaxCarrying {
		RouteToNearestStorage(gl, v)
	}
}

func RouteToNearestStorage(gl models.GameLoop, v *models.Villager) {
	b, found := FindNearestStorage(gl, v.X, v.Y, v.OwnerID)
	if !found {
		v.State = "idle"
		return
	}

	dx := float64(b.X) - float64(v.X)
	dy := float64(b.Y) - float64(v.Y)
	dist := math.Sqrt(dx*dx + dy*dy)

	if dist <= 2.5 {
		DepositResources(gl, v)
		return
	}

	PathfindToBuilding(gl, v, b)
}

func UpdateVillagerGathering(gl models.GameLoop, v *models.Villager) {
	if v.State != "gathering" || v.TargetResourceID == 0 {
		return
	}

	if v.CarryingQty >= v.MaxCarrying {
		RouteToNearestStorage(gl, v)
		return
	}

	res, exists := gl.State.Resources[v.TargetResourceID]
	if !exists || res.Amount <= 0 {
		v.TargetResourceID = 0
		v.State = "idle"
		return
	}

	dx := float64(res.X) - float64(v.X)
	dy := float64(res.Y) - float64(v.Y)
	dist := math.Sqrt(dx*dx + dy*dy)

	if dist > 1.5 {
		PathfindToAdjacentResource(gl, v, res.X, res.Y)
		return
	}

	v.GatherTick++
	if v.GatherTick >= 10 {
		ExecuteHarvest(gl, v, res)
	}
}

func PathfindToAdjacentResource(gl models.GameLoop, v *models.Villager, rx, ry int) {
	adjX, adjY, found := models.FindAdjacentWalkableTile(gl, int(math.Round(float64(v.X))), int(math.Round(float64(v.Y))), rx, ry)
	if found {
		start := models.Point{X: int(math.Round(float64(v.X))), Y: int(math.Round(float64(v.Y)))}
		end := models.Point{X: adjX, Y: adjY}
		path := ai.FindPath(gl.State.Grid, start, end)
		if len(path) > 0 {
			v.Path = path
			v.State = "moving"
		}
	}
}

func ResumeHarvestingOrIdle(gl models.GameLoop, v *models.Villager) {
	if v.TargetResourceID != 0 {
		res, exists := gl.State.Resources[v.TargetResourceID]
		if exists && res.Amount > 0 {
			adjX, adjY, found := models.FindAdjacentWalkableTile(gl, int(math.Round(float64(v.X))), int(math.Round(float64(v.Y))), res.X, res.Y)
			if found {
				start := models.Point{X: int(math.Round(float64(v.X))), Y: int(math.Round(float64(v.Y)))}
				end := models.Point{X: adjX, Y: adjY}
				path := ai.FindPath(gl.State.Grid, start, end)
				if len(path) > 0 {
					v.Path = path
					v.State = "moving"
					return
				}
			}
		}
		v.TargetResourceID = 0
	}
	v.State = "idle"
}
