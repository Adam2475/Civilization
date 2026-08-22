package models

type EntityType uint16

const (
	TypeUnknown  EntityType = iota // 0 (Default value if uninitialized)
	TypePlayer                     // 1
	TypeTree                       // 2
	TypeRock                       // 3
	TypeVillager                   // 4
)

type Entity struct {
	ID             int
	Type           EntityType
	OwnerID        int
	ResourceAmount int
	Inventory      Resources
}
