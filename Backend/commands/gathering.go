/*
 * Implementa la logica e il comportamento dei villici durante la raccolta di risorse.
 * Controlla il raggiungimento della capacità massima dell'inventario, la prossimità
 * geometrica alla risorsa sul terreno, l'aggiornamento dei tick di raccolta e il deposito dei materiali.
 */

package commands

import (
	"math"

	"backend/ai"
	"backend/debug"
	"backend/models"
)

func (gl *GameLoop) updateVillagerGathering(v *models.Villager) {
	if v.State != "gathering" || v.TargetResourceID == 0 {
		return
	}

	if v.CarryingQty >= v.MaxCarrying {
		gl.routeToNearestStorage(v)
		return
	}

	res, exists := gl.state.Resources[v.TargetResourceID]
	if !exists || res.Amount <= 0 {
		v.TargetResourceID = 0
		v.State = "idle"
		return
	}

	dx := float64(res.X) - float64(v.X)
	dy := float64(res.Y) - float64(v.Y)
	dist := math.Sqrt(dx*dx + dy*dy)

	if dist > 1.5 {
		gl.pathfindToAdjacentResource(v, res.X, res.Y)
		return
	}

	v.GatherTick++
	if v.GatherTick >= 10 {
		gl.executeHarvest(v, res)
	}
}

func (gl *GameLoop) pathfindToAdjacentResource(v *models.Villager, rx, ry int) {
	adjX, adjY, found := gl.findAdjacentWalkableTile(int(math.Round(float64(v.X))), int(math.Round(float64(v.Y))), rx, ry)
	if found {
		start := models.Point{X: int(math.Round(float64(v.X))), Y: int(math.Round(float64(v.Y)))}
		end := models.Point{X: adjX, Y: adjY}
		path := ai.FindPath(gl.state.Grid, start, end)
		if len(path) > 0 {
			v.Path = path
			v.State = "moving"
		}
	}
}

func (gl *GameLoop) executeHarvest(v *models.Villager, res *models.Resource) {
	v.GatherTick = 0
	v.CarryingQty++
	res.Amount--

	if res.Amount <= 0 {
		delete(gl.state.Resources, v.TargetResourceID)
		gl.state.Grid.FreeTile(res.X, res.Y)
		v.TargetResourceID = 0
	}

	if v.CarryingQty >= v.MaxCarrying {
		gl.routeToNearestStorage(v)
	}
}

func (gl *GameLoop) routeToNearestStorage(v *models.Villager) {
	b, found := gl.findNearestStorage(v.X, v.Y, v.OwnerID)
	if !found {
		v.State = "idle"
		return
	}

	dx := float64(b.X) - float64(v.X)
	dy := float64(b.Y) - float64(v.Y)
	dist := math.Sqrt(dx*dx + dy*dy)

	if dist <= 2.5 {
		gl.depositResources(v)
		return
	}

	gl.pathfindToBuilding(v, b)
}

func (gl *GameLoop) pathfindToBuilding(v *models.Villager, b *models.Building) {
	adjX, adjY, foundAdj := gl.findAdjacentWalkableBuildingTile(int(math.Round(float64(v.X))), int(math.Round(float64(v.Y))), b)
	if foundAdj {
		start := models.Point{X: int(math.Round(float64(v.X))), Y: int(math.Round(float64(v.Y)))}
		end := models.Point{X: adjX, Y: adjY}
		path := ai.FindPath(gl.state.Grid, start, end)
		if len(path) > 0 {
			v.Path = path
			v.State = "moving"
			v.TargetStorageID = b.ID
			return
		}
	}
	v.State = "idle"
}

func (gl *GameLoop) depositResources(v *models.Villager) {
	player, exists := gl.state.Players[v.OwnerID]
	if exists {
		gl.addResourcesToPlayer(player, v)
		if gl.OnPlayerResourcesUpdate != nil {
			gl.OnPlayerResourcesUpdate(v.OwnerID, player.Wood, player.Food, player.Gold, player.Stone)
		}
	}

	v.CarryingQty = 0
	v.TargetStorageID = 0

	gl.resumeHarvestingOrIdle(v)
}

func (gl *GameLoop) addResourcesToPlayer(player *Player, v *models.Villager) {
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

func (gl *GameLoop) resumeHarvestingOrIdle(v *models.Villager) {
	if v.TargetResourceID != 0 {
		res, exists := gl.state.Resources[v.TargetResourceID]
		if exists && res.Amount > 0 {
			adjX, adjY, found := gl.findAdjacentWalkableTile(int(math.Round(float64(v.X))), int(math.Round(float64(v.Y))), res.X, res.Y)
			if found {
				start := models.Point{X: int(math.Round(float64(v.X))), Y: int(math.Round(float64(v.Y)))}
				end := models.Point{X: adjX, Y: adjY}
				path := ai.FindPath(gl.state.Grid, start, end)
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
