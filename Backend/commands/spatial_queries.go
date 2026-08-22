/*
 * Gestisce i calcoli di prossimità geometrica e di navigazione sulla griglia di gioco.
 * Include algoritmi di ricerca per i depositi più vicini e per la ricerca di tile libere
 * adiacenti ad entità o strutture di costruzione ingombranti.
 */

package commands

import (
	"math"

	"backend/models"
)

func (gl *GameLoop) findNearestStorage(vx, vy float32, ownerID uint32) (*models.Building, bool) {
	var bestBuilding *models.Building
	bestDist := math.MaxFloat64

	for _, b := range gl.state.Buildings {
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

func (gl *GameLoop) findAdjacentWalkableTile(startX, startY, targetX, targetY int) (int, int, bool) {
	dirs := [][2]int{
		{0, 1}, {1, 0}, {0, -1}, {-1, 0},
		{1, 1}, {1, -1}, {-1, 1}, {-1, -1},
	}

	bestX, bestY := -1, -1
	bestDist := math.MaxFloat64
	found := false

	for _, d := range dirs {
		nx, ny := targetX+d[0], targetY+d[1]
		tile, err := gl.state.Grid.GetTile(nx, ny)
		if err == nil && tile.Walkable {
			dx := float64(nx - startX)
			dy := float64(ny - startY)
			dist := dx*dx + dy*dy
			if dist < bestDist {
				bestDist = dist
				bestX = nx
				bestY = ny
				found = true
			}
		}
	}
	return bestX, bestY, found
}

func (gl *GameLoop) findAdjacentWalkableBuildingTile(startX, startY int, b *models.Building) (int, int, bool) {
	bestX, bestY := -1, -1
	bestDist := math.MaxFloat64
	found := false

	for x := b.X - 1; x <= b.X+b.Width; x++ {
		for y := b.Y - 1; y <= b.Y+b.Height; y++ {
			if x == b.X-1 || x == b.X+b.Width || y == b.Y-1 || y == b.Y+b.Height {
				tile, err := gl.state.Grid.GetTile(x, y)
				if err == nil && tile.Walkable {
					dx := float64(x - startX)
					dy := float64(y - startY)
					dist := dx*dx + dy*dy
					if dist < bestDist {
						bestDist = dist
						bestX = x
						bestY = y
						found = true
					}
				}
			}
		}
	}
	return bestX, bestY, found
}
