package models

type Point struct {
	X, Y int
}

type Villager struct {
	Entity            // Embedding gives Villager all base Entity fields automatically!
	PathQueue []Point // Specialized field unique to mobile units
}
