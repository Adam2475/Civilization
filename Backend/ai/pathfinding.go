package ai

// import (
// 	"backend/models"
// )

// type Point struct {
// 	X, Y int
// }

// // FindPath calculates a step-by-step path from start to target using Breadth-First Search (BFS).
// func FindPath(m *models.Map, startX, startY, targetX, targetY int) []Point {
// 	if startX == targetX && startY == targetY {
// 		return nil
// 	}

// 	queue := [][]Point{{{X: startX, Y: startY}}}
// 	visited := map[Point]bool{{X: startX, Y: startY}: true}

// 	for len(queue) > 0 {
// 		path := queue[0]
// 		queue = queue[1:]
// 		current := path[len(path)-1]

// 		if current.X == targetX && current.Y == targetY {
// 			return path[1:] // Return steps excluding the starting position
// 		}

// 		neighbors := []Point{
// 			{X: current.X + 1, Y: current.Y},
// 			{X: current.X - 1, Y: current.Y},
// 			{X: current.X, Y: current.Y + 1},
// 			{X: current.X, Y: current.Y - 1},
// 		}

// 		for _, n := range neighbors {
// 			if n.X >= 0 && n.X < m.Width && n.Y >= 0 && n.Y < m.Height && !visited[n] {
// 				// Allow moving to the target tile if it's empty
// 				if m.Grid[n.Y][n.X].Entity == nil || (n.X == targetX && n.Y == targetY) {
// 					visited[n] = true
// 					newPath := append([]Point(nil), path...)
// 					newPath = append(newPath, n)
// 					queue = append(queue, newPath)
// 				}
// 			}
// 		}
// 	}
// 	return nil
// }
