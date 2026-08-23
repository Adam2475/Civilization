package network

import (
	"encoding/json"
	"log"

	"backend/commands"
	"backend/models"

	"github.com/gorilla/websocket"
)

func HandleCommands(gameState *models.Game, conn *websocket.Conn, user *models.User) {
	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			break
		}

		var env Envelope
		if err := json.Unmarshal(message, &env); err != nil {
			log.Printf("Errore parsing busta WebSocket: %v", err)
			continue
		}

		payloadBytes, err := json.Marshal(env.Payload)
		if err != nil {
			continue
		}

		gameState.StateMutex.Lock()

		switch env.Type {
		case "MOVE":
			var moveData MovePayload
			if err := json.Unmarshal(payloadBytes, &moveData); err == nil {
				for _, unitID := range moveData.UnitIDs {
					commands.OrderUnitMove(gameState, unitID, moveData.TargetX, moveData.TargetY)
				}
			}

		case "HARVEST":
			var harvestData HarvestPayload
			if err := json.Unmarshal(payloadBytes, &harvestData); err == nil {
				commands.OrderUnitHarvest(gameState, harvestData.UnitIDs, harvestData.TargetID)
			}

		case "BUILD":
			var buildData BuildPayload
			if err := json.Unmarshal(payloadBytes, &buildData); err == nil {
				commands.OrderUnitBuild(gameState, uint32(user.ID), buildData.BuildingType, buildData.TileX, buildData.TileY)
			}
		}

		gameState.StateMutex.Unlock()
	}
}