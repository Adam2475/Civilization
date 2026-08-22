package models

type BuildingType string

const (
	TownCenter BuildingType = "town_center"
	House      BuildingType = "house"
	Storage    BuildingType = "storage"
)

type Building struct {
	ID        uint32       `json:"id"`
	OwnerID   uint32       `json:"owner_id"`
	Type      BuildingType `json:"type"`
	X         int          `json:"x"`
	Y         int          `json:"y"`
	Width     int          `json:"width"`  // Ingombro in celle (es. 3x3 per TC)
	Height    int          `json:"height"` // Ingombro in celle
	Health    int          `json:"health"`
	MaxHealth int          `json:"max_health"`
	Completed bool         `json:"completed"`
}

func NewBuilding(id uint32, ownerID uint32, bType BuildingType, x, y int) *Building {
	width, height, maxHealth := 1, 1, 100

	switch bType {
	case TownCenter:
		width, height = 3, 3
		maxHealth = 1500
	case House:
		width, height = 2, 2
		maxHealth = 500
	case Storage:
		width, height = 2, 2
		maxHealth = 600
	}

	return &Building{
		ID:        id,
		OwnerID:   ownerID,
		Type:      bType,
		X:         x,
		Y:         y,
		Width:     width,
		Height:    height,
		Health:    maxHealth,
		MaxHealth: maxHealth,
		Completed: true, // Per ora li creiamo già completi nei test
	}
}
