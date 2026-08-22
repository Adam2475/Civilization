package models

// ClientCommand represents a JSON message sent from the player to the server.
type ClientCommand struct {
	Action     string `json:"action"`
	VillagerID int    `json:"villager_id,omitempty"`
	TargetX    int    `json:"target_x,omitempty"`
	TargetY    int    `json:"target_y,omitempty"`
}

// ServerResponse represents a JSON message sent from the server back to the player.
type ServerResponse struct {
	Type    string      `json:"type"`
	Payload interface{} `json:"payload"`
}
