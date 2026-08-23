package commands

import (
	"math"

	"backend/ai"
	"backend/debug"
	"backend/models"
)

func OrderUnitMove(gameState *models.Game, unitID uint32, targetX, targetY int) {
	v, ok := gameState.Villagers[unitID]
	if !ok {
		return
	}

	v.TargetResourceID = 0
	v.TargetStorageID = 0

	var targetBuilding *models.Building
	for _, b := range gameState.Buildings {
		if b.OwnerID == v.OwnerID && (b.Type == "town_center" || b.Type == "storage") {
			if targetX >= b.X && targetX < b.X+b.Width && targetY >= b.Y && targetY < b.Y+b.Height {
				targetBuilding = b
				break
			}
		}
	}

	if targetBuilding != nil && v.CarryingQty > 0 {
		adjX, adjY, found := FindAdjacentWalkableBuildingTile(gameState, int(math.Round(float64(v.X))), int(math.Round(float64(v.Y))), targetBuilding)
		if found {
			start := models.Point{X: int(math.Round(float64(v.X))), Y: int(math.Round(float64(v.Y)))}
			end := models.Point{X: adjX, Y: adjY}
			path := ai.FindPath(gameState.WorldMap, start, end)
			if len(path) > 0 {
				v.Path = path
				v.State = "moving"
				v.TargetStorageID = targetBuilding.ID
				debug.Debug("Unità %d inviata manualmente a scaricare le risorse presso l'edificio %d", unitID, targetBuilding.ID)
				return
			}
		}
	}

	startX := int(math.Round(float64(v.X)))
	startY := int(math.Round(float64(v.Y)))

	start := models.Point{X: startX, Y: startY}
	end := models.Point{X: targetX, Y: targetY}

	path := ai.FindPath(gameState.WorldMap, start, end)
	if len(path) > 0 {
		v.Path = path
		v.State = "moving"
		debug.Debug("Unità %d in viaggio verso (%d, %d)", unitID, targetX, targetY)
	}
}

func OrderUnitHarvest(gameState *models.Game, unitIDs []uint32, resourceID uint32) {
	res, exists := gameState.Resources[resourceID]
	if !exists {
		return
	}

	for _, id := range unitIDs {
		v, ok := gameState.Villagers[id]
		if !ok {
			continue
		}
		v.TargetResourceID = resourceID
		v.CarryingType = res.Type
		v.TargetStorageID = 0

		startX := int(math.Round(float64(v.X)))
		startY := int(math.Round(float64(v.Y)))

		adjX, adjY, found := FindAdjacentWalkableTile(gameState, startX, startY, res.X, res.Y)
		if !found {
			v.State = "idle"
			continue
		}

		start := models.Point{X: startX, Y: startY}
		end := models.Point{X: adjX, Y: adjY}

		path := ai.FindPath(gameState.WorldMap, start, end)
		if len(path) > 0 {
			v.Path = path
			v.State = "moving"
		} else {
			dx := float64(res.X) - float64(v.X)
			dy := float64(res.Y) - float64(v.Y)
			dist := math.Sqrt(dx*dx + dy*dy)
			if dist <= 1.5 {
				v.State = "gathering"
			} else {
				v.State = "idle"
			}
		}
	}
}

func OrderUnitBuild(gameState *models.Game, playerID uint32, buildingType string, tileX, tileY int) {
	p, exists := gameState.Players[playerID]
	if !exists {
		return
	}

	cost := getBuildingCost(buildingType)
	if cost == -1 {
		return
	}

	if p.Wood < cost {
		debug.Error("Risorse insufficienti per edificare %s. Richiesto: %d, Disponibile: %d", buildingType, cost, p.Wood)
		return
	}

	width, height := 2, 2
	if !isAreaBuildable(gameState, tileX, tileY, width, height) {
		return
	}

	p.Wood -= cost
	instantiateBuilding(gameState, playerID, buildingType, tileX, tileY, width, height, p.Wood)
}

func getBuildingCost(buildingType string) int {
	switch buildingType {
	case "house":
		return 30
	case "storage":
		return 100
	default:
		return -1
	}
}

func isAreaBuildable(gameState *models.Game, tileX, tileY, width, height int) bool {
	for dx := 0; dx < width; dx++ {
		for dy := 0; dy < height; dy++ {
			tile, err := gameState.WorldMap.GetTile(tileX+dx, tileY+dy)
			if err != nil || !tile.Walkable {
				debug.Error("Posizione di costruzione ostruita o fuori mappa a (%d, %d)", tileX+dx, tileY+dy)
				return false
			}
		}
	}
	return true
}

func instantiateBuilding(gameState *models.Game, playerID uint32, buildingType string, tileX, tileY, width, height, remainingWood int) {
	bID := gameState.GenerateUniqueID()
	b := models.NewBuilding(bID, playerID, models.BuildingType(buildingType), tileX, tileY)
	gameState.Buildings[bID] = b

	for dx := 0; dx < width; dx++ {
		for dy := 0; dy < height; dy++ {
			gameState.WorldMap.OccupyTile(tileX+dx, tileY+dy, bID, buildingType, false)
		}
	}

	debug.Info("Edificato con successo %s ID %d a (%d, %d). Risorse rimanenti Legno: %d", buildingType, bID, tileX, tileY, remainingWood)
}