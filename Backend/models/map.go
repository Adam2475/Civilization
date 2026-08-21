package models

type Map struct {
	Width  int
	Height int
	Grid   [][]Cell
}

func NewMap(width, height int) *Map {
	grid := make([][]Cell, height)
	for y := range grid {
		grid[y] = make([]Cell, width)
		for x := range grid[y] {
			grid[y][x] = Cell{
				X: x,
				Y: y,
			}
		}
	}

	return &Map{
		Width:  width,
		Height: height,
		Grid:   grid,
	}
}
