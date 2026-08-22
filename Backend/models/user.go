package models

// Resources holds the current inventory for a player.
type Resources struct {
	Wood  int
	Stone int
	Gold  int
}

// User represents a player connected to the game.
type User struct {
	ID       int
	Username string
	X        int
	Y        int
	CastleX  int // Tracks where their Castle is built
	CastleY  int
	Wallet   Resources
	Send     chan ServerResponse // The inbox for messages heading to the client
}
