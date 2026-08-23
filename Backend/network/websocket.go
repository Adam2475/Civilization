package network

import (
	"log"
	"net/http"

	"backend/debug"
	"backend/endpoints"
	"backend/game"
	"backend/models"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func StartServer(gameState *models.Game, port string) {
	// ---> NEW: Serve static frontend files from the "public" folder <---
	fs := http.FileServer(http.Dir("./public"))
	http.Handle("/", fs)

	// Nuova rotta dedicata per l'health check di Docker
	http.HandleFunc("/health", endpoints.HealthCheckHandler)

	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		handleConnection(gameState, w, r)
	})

	log.Printf("Server running. Open http://localhost%s in your browser", port)

	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func handleConnection(gameState *models.Game, w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("WebSocket Upgrade Failed:", err)
		return
	}

	// 1. Delegate the spawn logic to the game package
	newUser, err := game.SpawnPlayer(gameState)
	if err != nil {
		log.Println("Connection rejected:", err)
		conn.Close()
		return
	}

	log.Printf(">>> NEW PLAYER CONNECTED! ID: %d Spawned randomly at (%d, %d) <<<", newUser.ID, newUser.X, newUser.Y)
	debug.LogGameState(gameState, "PLAYER_JOINED")

	// ---> NEW: Start the Write Pump Goroutine <---
	go func() {
		for msg := range newUser.Send {
			if err := conn.WriteJSON(msg); err != nil {
				break
			}
		}
	}()

	//sectorSize := 20
	// xOffset := newUser.X - (sectorSize / 2)
	// yOffset := newUser.Y - (sectorSize / 2)

	initPayload := models.ServerResponse{
		Type: "INIT_MAP", // <-- Allineato con il frontend
		Payload: map[string]interface{}{
			"player_id": newUser.ID,
			"sector": map[string]interface{}{
				"x_offset": 0,
				"y_offset": 0,
				"size":     gameState.WorldMap.Width,
			},
		},
	}
	newUser.Send <- initPayload

	defer func() {
		game.DespawnPlayer(gameState, newUser)
		close(newUser.Send)
		conn.Close()
		log.Printf("<<< PLAYER DISCONNECTED! ID: %d <<<", newUser.ID)
		debug.LogGameState(gameState, "PLAYER_LEFT")
	}()

	// Command Router (The Read Loop)
	HandleCommands(gameState, conn, newUser)
}
