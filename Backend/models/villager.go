package models

type VillagerState string

const (
	Idle      VillagerState = "idle"
	Moving    VillagerState = "moving"
	Gathering VillagerState = "gathering"
	Returning VillagerState = "returning"
)

// Gender rappresenta il genere del villager (ottimizzato come singolo carattere per risparmiare memoria).
type Gender string

const (
	GenderMale   Gender = "m"
	GenderFemale Gender = "f"
)

type Villager struct {
	ID               uint32        `json:"id"`
	OwnerID          uint32        `json:"owner_id"`
	X                float32       `json:"x"` // Posizione X (con decimali per movimento fluido)
	Y                float32       `json:"y"` // Posizione Y (con decimali per movimento fluido)
	TargetX          int           `json:"target_x"`
	TargetY          int           `json:"target_y"`
	Speed            float32       `json:"speed"` // Spostamento in celle per Tick
	Health           int           `json:"health"`
	MaxHealth        int           `json:"max_health"`
	State            VillagerState `json:"state"`
	Path             []Point       `json:"-"`
	CarryingType     ResourceType  `json:"carrying_type"`
	CarryingQty      int           `json:"carrying_qty"`
	MaxCarrying      int           `json:"max_carrying"`
	TargetResourceID uint32        `json:"target_resource_id,omitempty"`
	TargetStorageID  uint32        `json:"target_storage_id,omitempty"`
	GatherTick       int           `json:"-"`
	Gender           Gender        `json:"gender"` // Campo ottimizzato per distinguere il modello 3D
}

func NewVillager(id uint32, ownerID uint32, x, y float32, gender Gender) *Villager {
	return &Villager{
		ID:           id,
		OwnerID:      ownerID,
		X:            x,
		Y:            y,
		TargetX:      int(x),
		TargetY:      int(y),
		Speed:        0.1, // Spostamento ad ogni tick del server (10Hz)
		Health:       25,
		MaxHealth:    25,
		State:        Idle,
		MaxCarrying:  10,
		CarryingQty:  0,
		CarryingType: "",
		Gender:       gender,
	}
}
