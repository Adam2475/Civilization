package models

import "math"

func FindAdjacentWalkableBuildingTile(gl GameLoop, startX, startY int, b *Building) (int, int, bool) {
	bestX, bestY := -1, -1
	bestDist := math.MaxFloat64
	found := false

	for x := b.X - 1; x <= b.X+b.Width; x++ {
		for y := b.Y - 1; y <= b.Y+b.Height; y++ {
			if x == b.X-1 || x == b.X+b.Width || y == b.Y-1 || y == b.Y+b.Height {
				tile, err := gl.State.Grid.GetTile(x, y)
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
