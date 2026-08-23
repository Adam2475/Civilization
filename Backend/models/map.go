package models

import "errors"

type Map struct {
	Width  int
	Height int
	Tiles  [][]Tile
}

func NewMap(width, height int) *Map {
	grid := make([][]Tile, height)
	for y := range grid {
		grid[y] = make([]Tile, width)
		for x := range grid[y] {
			grid[y][x] = Tile{
				X: x,
				Y: y,
			}
		}
	}

	return &Map{
		Width:  width,
		Height: height,
		Tiles:  grid,
	}
}

// GetTile restituisce una copia dello stato di una specifica cella.
func (g *Map) GetTile(x, y int) (Tile, error) {
	if x < 0 || x >= g.Width || y < 0 || y >= g.Height {
		return Tile{}, errors.New("coordinate fuori dai confini della mappa")
	}
	return g.Tiles[y][x], nil // Corretto da x, y a y, x
}

// FreeTile libera una cella ripristinando lo stato di default (transitabile).
func (g *Map) FreeTile(x, y int) error {
	if x < 0 || x >= g.Width || y < 0 || y >= g.Height {
		return errors.New("coordinate fuori dai confini")
	}
	g.Tiles[y][x].EntityID = 0 // Corretto da x, y a y, x
	g.Tiles[y][x].EntityType = ""
	g.Tiles[y][x].Walkable = true
	return nil
}

// OccupyTile assegna un'entità a una cella e ne aggiorna la transitabilità.
func (g *Map) OccupyTile(x, y int, entityID uint32, entityType string, walkable bool) error {
	if x < 0 || x >= g.Width || y < 0 || y >= g.Height {
		return errors.New("coordinate fuori dai confini")
	}
	g.Tiles[y][x].EntityID = entityID // Corretto da x, y a y, x
	g.Tiles[y][x].EntityType = entityType
	g.Tiles[y][x].Walkable = walkable
	return nil
}

// SetWalkable modifica lo stato di transitabilità di una determinata cella.
func (g *Map) SetWalkable(x, y int, walkable bool) error {
	if x < 0 || x >= g.Width || y < 0 || y >= g.Height {
		return errors.New("coordinate fuori dai confini")
	}
	g.Tiles[y][x].Walkable = walkable // Corretto da x, y a y, x
	return nil
}