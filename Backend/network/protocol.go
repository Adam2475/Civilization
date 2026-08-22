package network

// Envelope rappresenta il contenitore generico per tutti i messaggi WebSocket.
type Envelope struct {
	Type    string      `json:"type"`
	Payload interface{} `json:"payload"`
}

// Client Messages (C2S)

type MovePayload struct {
	UnitIDs []uint32 `json:"unit_ids"`
	TargetX int      `json:"target_x"`
	TargetY int      `json:"target_y"`
}

type BuildPayload struct {
	BuildingType string `json:"building_type"`
	TileX        int    `json:"tile_x"`
	TileY        int    `json:"tile_y"`
}

type HarvestPayload struct {
	UnitIDs  []uint32 `json:"unit_ids"`
	TargetID uint32   `json:"target_id"`
}

// Server Messages (S2C)

type InitMapPayload struct {
	PlayerID  uint32        `json:"player_id"`
	MapWidth  int           `json:"map_width"`
	MapHeight int           `json:"map_height"`
	Sector    SectorPayload `json:"sector"`
}

type SectorPayload struct {
	XOffset int `json:"x_offset"`
	YOffset int `json:"y_offset"`
	Size    int `json:"size"`
}

type EntityNetwork struct {
	ID           uint32  `json:"id"`
	OwnerID      uint32  `json:"owner_id"`
	Type         string  `json:"type"` // "villager", "town_center", "house", "tree", "gold"
	State        string  `json:"state"`
	CurrentX     float32 `json:"current_x"`
	CurrentY     float32 `json:"current_y"`
	TargetX      int     `json:"target_x"`
	TargetY      int     `json:"target_y"`
	Speed        float32 `json:"speed"`
	Health       int     `json:"health"`
	CarryingType string  `json:"carrying_type,omitempty"`
	CarryingQty  int     `json:"carrying_qty,omitempty"`
	MaxCarrying  int     `json:"max_carrying,omitempty"`
	Gender       string  `json:"gender,omitempty"`
}

type GameTickPayload struct {
	Tick     uint64          `json:"tick"`
	Entities []EntityNetwork `json:"entities"`
}

type TileUpdate struct {
	X        int    `json:"x"`
	Y        int    `json:"y"`
	Walkable bool   `json:"walkable"`
	EntityID uint32 `json:"entity_id"`
}

type GridUpdatePayload struct {
	Tiles []TileUpdate `json:"tiles"`
}

type HudUpdatePayload struct {
	TargetID string `json:"target_id"`
	HTML     string `json:"html"`
}

type PlayerResourcesPayload struct {
	Wood  int `json:"wood"`
	Food  int `json:"food"`
	Gold  int `json:"gold"`
	Stone int `json:"stone"`
}