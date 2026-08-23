package models

import (
	"math"
)

/**

in Go: i nomi che iniziano con la lettera minuscola sono privati (visibili solo all'interno del loro stesso package),
mentre quelli che iniziano con la maiuscola sono pubblici (esportati e visibili anche dagli altri package).

*/

func FindAdjacentWalkableTile(gl GameLoop, startX, startY, targetX, targetY int) (int, int, bool) {
	dirs := [][2]int{
		{0, 1}, {1, 0}, {0, -1}, {-1, 0},
		{1, 1}, {1, -1}, {-1, 1}, {-1, -1},
	}

	bestX, bestY := -1, -1
	bestDist := math.MaxFloat64
	found := false

	for _, d := range dirs {
		nx, ny := targetX+d[0], targetY+d[1]
		tile, err := gl.State.Grid.GetTile(nx, ny)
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
