package commands

import (
	"math"

	"backend/ai"
	"backend/debug"
	"backend/models"
)

func UpdateVillagerGathering(gameState *models.Game, v *models.Villager) {
	if v.State != "gathering" || v.TargetResourceID == 0 {
		return
	}

	if v.CarryingQty >= v.MaxCarrying {
		routeToNearestStorage(gameState, v)
		return
	}

	res, exists := gameState.Resources[v.TargetResourceID]
	if !exists || res.Amount <= 0 {
		v.TargetResourceID = 0
		v.State = "idle"
		return
	}

	dx := float64(res.X) - float64(v.X)
	dy := float64(res.Y) - float64(v.Y)
	dist := math.Sqrt(dx*dx + dy*dy)

	if dist > 1.5 {
		pathfindToAdjacentResource(gameState, v, res.X, res.Y)
		return
	}

	v.GatherTick++
	if v.GatherTick >= 10 {
		executeHarvest(gameState, v, res)
	}
}

func pathfindToAdjacentResource(gameState *models.Game, v *models.Villager, rx, ry int) {
	adjX, adjY, found := FindAdjacentWalkableTile(gameState, int(math.Round(float64(v.X))), int(math.Round(float64(v.Y))), rx, ry)
	if found {
		start := models.Point{X: int(math.Round(float64(v.X))), Y: int(math.Round(float64(v.Y)))}
		end := models.Point{X: adjX, Y: adjY}
		path := ai.FindPath(gameState.WorldMap, start, end)
		if len(path) > 0 {
			v.Path = path
			v.State = "moving"
		}
	}
}

func executeHarvest(gameState *models.Game, v *models.Villager, res *models.Resource) {
	v.GatherTick = 0
	v.CarryingQty++
	res.Amount--

	if res.Amount <= 0 {
		delete(gameState.Resources, v.TargetResourceID)
		gameState.WorldMap.FreeTile(res.X, res.Y)
		v.TargetResourceID = 0
	}

	if v.CarryingQty >= v.MaxCarrying {
		routeToNearestStorage(gameState, v)
	}
}

func routeToNearestStorage(gameState *models.Game, v *models.Villager) {
	b, found := FindNearestStorage(gameState, v.X, v.Y, v.OwnerID)
	if !found {
		v.State = "idle"
		return
	}

	dx := float64(b.X) - float64(v.X)
	dy := float64(b.Y) - float64(v.Y)
	dist := math.Sqrt(dx*dx + dy*dy)

	if dist <= 2.5 {
		DepositResources(gameState, v)
		return
	}

	pathfindToBuilding(gameState, v, b)
}

func pathfindToBuilding(gameState *models.Game, v *models.Villager, b *models.Building) {
	adjX, adjY, foundAdj := FindAdjacentWalkableBuildingTile(gameState, int(math.Round(float64(v.X))), int(math.Round(float64(v.Y))), b)
	if foundAdj {
		start := models.Point{X: int(math.Round(float64(v.X))), Y: int(math.Round(float64(v.Y)))}
		end := models.Point{X: adjX, Y: adjY}
		path := ai.FindPath(gameState.WorldMap, start, end)
		if len(path) > 0 {
			v.Path = path
			v.State = "moving"
			v.TargetStorageID = b.ID
			return
		}
	}
	v.State = "idle"
}

func DepositResources(gameState *models.Game, v *models.Villager) {
	player, exists := gameState.Players[v.OwnerID]
	if exists {
		addResourcesToPlayer(player, v)
	}

	v.CarryingQty = 0
	v.TargetStorageID = 0

	resumeHarvestingOrIdle(gameState, v)
}

func addResourcesToPlayer(player *models.Player, v *models.Villager) {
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

func resumeHarvestingOrIdle(gameState *models.Game, v *models.Villager) {
	if v.TargetResourceID != 0 {
		res, exists := gameState.Resources[v.TargetResourceID]
		if exists && res.Amount > 0 {
			adjX, adjY, found := FindAdjacentWalkableTile(gameState, int(math.Round(float64(v.X))), int(math.Round(float64(v.Y))), res.X, res.Y)
			if found {
				start := models.Point{X: int(math.Round(float64(v.X))), Y: int(math.Round(float64(v.Y)))}
				end := models.Point{X: adjX, Y: adjY}
				path := ai.FindPath(gameState.WorldMap, start, end)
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