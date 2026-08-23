package models

import "math"

func findNearestStorage(gl GameLoop, vx, vy float32, ownerID uint32) (*Building, bool) {
	var bestBuilding *Building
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
