package models

// Cell represents a single tile on the grid.
// type Cell struct {
// 	X int
// 	Y int
// 	//Terrain int
// 	Entity *Entity // Nullable: holds an Entity, or nil if the cell is empty
// }

// Tile rappresenta una singola cella della griglia di gioco.
type Tile struct {
	X          int    `json:"x"`
	Y          int    `json:"y"`
	Walkable   bool   `json:"walkable"`
	EntityID   uint32 `json:"entity_id,omitempty"`   // ID dell'entità sopra la cella (0 se vuota)
	EntityType string `json:"entity_type,omitempty"` // "unit", "building", "resource" o vuoto
	Entity     *Entity
}
