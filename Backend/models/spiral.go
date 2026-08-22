package models

// SectorOffset rappresenta lo scostamento di coordinate per il settore di un giocatore.
type SectorOffset struct {
	X int
	Y int
}

// GetSpiralSector calcola lo scostamento del settore in base all'indice del giocatore
// utilizzando un algoritmo a spirale quadrata in senso orario.
func GetSpiralSector(playerIndex int) SectorOffset {
	if playerIndex < 0 {
		return SectorOffset{X: 0, Y: 0}
	}

	x, y := 0, 0
	dx, dy := 0, -1
	step := 1
	segmentCount := 0
	segmentPassed := 0

	for i := 0; i < playerIndex; i++ {
		if segmentPassed == step {
			segmentPassed = 0
			dx, dy = -dy, dx // Ruota la direzione di 90 gradi
			segmentCount++
			if segmentCount%2 == 0 {
				step++
			}
		}
		x += dx
		y += dy
		segmentPassed++
	}

	return SectorOffset{X: x, Y: y}
}
