package models

// Cell represents a single tile on the grid.
type Cell struct {
	X int
	Y int
	//Terrain int
	Entity *Entity // Nullable: holds an Entity, or nil if the cell is empty
}
