package models

type ResourceType string

const (
	Tree  ResourceType = "tree"
	Gold  ResourceType = "gold"
	Stone ResourceType = "stone"
)

type Resource struct {
	ID     uint32       `json:"id"`
	Type   ResourceType `json:"type"`
	X      int          `json:"x"`
	Y      int          `json:"y"`
	Amount int          `json:"amount"`
	MaxAmt int          `json:"max_amount"`
}

func NewResource(id uint32, rType ResourceType, x, y int) *Resource {
	amount := 100
	switch rType {
	case Tree:
		amount = 200 // 200 unità di legna per albero (risorsa finita)
	case Gold:
		amount = 800 // 800 oro per giacimento
	case Stone:
		amount = 350 // 350 pietra per giacimento
	}

	return &Resource{
		ID:     id,
		Type:   rType,
		X:      x,
		Y:      y,
		Amount: amount,
		MaxAmt: amount,
	}
}
