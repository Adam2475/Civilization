package ai

import (
	"container/heap"
	"math"

	"backend/models"
)

type node struct {
	x, y    int
	g, h, f float64
	parent  *node
	index   int
}

type priorityQueue []*node

func (pq priorityQueue) Len() int           { return len(pq) }
func (pq priorityQueue) Less(i, j int) bool { return pq[i].f < pq[j].f }
func (pq priorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
	pq[i].index = i
	pq[j].index = j
}
func (pq *priorityQueue) Push(x interface{}) {
	n := len(*pq)
	no := x.(*node)
	no.index = n
	*pq = append(*pq, no)
}
func (pq *priorityQueue) Pop() interface{} {
	old := *pq
	n := len(old)
	no := old[n-1]
	old[n-1] = nil
	no.index = -1
	*pq = old[0 : n-1]
	return no
}

func heuristic(x1, y1, x2, y2 int) float64 {
	// Distanza diagonale (permette movimenti in 8 direzioni)
	dx := math.Abs(float64(x1 - x2))
	dy := math.Abs(float64(y1 - y2))
	return (dx + dy) + (math.Sqrt(2)-2)*math.Min(dx, dy)
}

// FindPath esegue la ricerca A* sulla griglia logica. Restituisce una fetta di punti dal primo passo alla destinazione.
func FindPath(grid *models.Map, start, end models.Point) []models.Point {
	// Controllo preliminare dei confini e della transitabilità della destinazione
	if end.X < 0 || end.X >= grid.Width || end.Y < 0 || end.Y >= grid.Height {
		return nil
	}
	destTile, err := grid.GetTile(end.X, end.Y)
	if err != nil || !destTile.Walkable {
		return nil
	}

	startNode := &node{x: start.X, y: start.Y, h: heuristic(start.X, start.Y, end.X, end.Y)}
	startNode.f = startNode.h

	openSet := &priorityQueue{startNode}
	heap.Init(openSet)

	closedSet := make(map[models.Point]bool)
	openMap := map[models.Point]*node{models.Point{X: start.X, Y: start.Y}: startNode}

	// Direzioni possibili: 8 direzioni (ortogonali + diagonali)
	dirs := []models.Point{
		{X: 0, Y: 1}, {X: 1, Y: 0}, {X: 0, Y: -1}, {X: -1, Y: 0},
		{X: 1, Y: 1}, {X: 1, Y: -1}, {X: -1, Y: 1}, {X: -1, Y: -1},
	}

	for openSet.Len() > 0 {
		curr := heap.Pop(openSet).(*node)
		currPt := models.Point{X: curr.x, Y: curr.y}

		if curr.x == end.X && curr.y == end.Y {
			// Ricostruzione del cammino a ritroso
			var path []models.Point
			for p := curr; p != nil; p = p.parent {
				path = append([]models.Point{{X: p.x, Y: p.y}}, path...)
			}
			// Escludiamo il punto di partenza dall'itinerario effettivo di movimento
			if len(path) > 1 {
				return path[1:]
			}
			return path
		}

		delete(openMap, currPt)
		closedSet[currPt] = true

		for _, dir := range dirs {
			nx, ny := curr.x+dir.X, curr.y+dir.Y
			neighborPt := models.Point{X: nx, Y: ny}

			if nx < 0 || nx >= grid.Width || ny < 0 || ny >= grid.Height {
				continue
			}
			if closedSet[neighborPt] {
				continue
			}

			tile, err := grid.GetTile(nx, ny)
			if err != nil || !tile.Walkable {
				continue
			}

			// Costo del movimento (1.0 ortogonale, ~1.414 diagonale)
			moveCost := 1.0
			if dir.X != 0 && dir.Y != 0 {
				moveCost = math.Sqrt(2)
			}

			tentativeG := curr.g + moveCost
			existingNode, inOpen := openMap[neighborPt]

			if !inOpen || tentativeG < existingNode.g {
				if !inOpen {
					n := &node{
						x:      nx,
						y:      ny,
						g:      tentativeG,
						h:      heuristic(nx, ny, end.X, end.Y),
						parent: curr,
					}
					n.f = n.g + n.h
					heap.Push(openSet, n)
					openMap[neighborPt] = n
				} else {
					existingNode.g = tentativeG
					existingNode.f = tentativeG + existingNode.h
					existingNode.parent = curr
					heap.Fix(openSet, existingNode.index)
				}
			}
		}
	}

	return nil // Nessun percorso valido trovato
}
