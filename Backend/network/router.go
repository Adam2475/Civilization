package network

import (
	"encoding/json"

	// "backend/commands"
	"backend/commands"
	"backend/models"

	"github.com/gorilla/websocket"
)

func HandleCommands(gameState *models.Game, conn *websocket.Conn, user *models.User) {
	for {
		_, payload, err := conn.ReadMessage()
		if err != nil {
			break
		}

		var cmd models.ClientCommand

		// Parse incoming JSON commands from the web client
		if err := json.Unmarshal(payload, &cmd); err != nil {
			user.Send <- models.ServerResponse{
				Type:    "error",
				Payload: "Invalid command format. Expected JSON.",
			}
			continue
		}

		// Dispatch action based on JSON payload
		switch cmd.Action {
		case "stats":
			commands.HandleStats(gameState, user)
		// case "gather":
		// 	commands.HandleGather(gameState, user)
		// case "move":
		// 	commands.HandleMoveVillagerTo(gameState, user, cmd.VillagerID, cmd.TargetX, cmd.TargetY)
		default:
			user.Send <- models.ServerResponse{
				Type:    "error",
				Payload: "Unknown command action: " + cmd.Action,
			}
		}
	}
}
