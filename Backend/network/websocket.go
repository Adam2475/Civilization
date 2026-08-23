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
	fs := http.FileServer(http.Dir("./public"))
	http.Handle("/", fs)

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

	newUser, err := game.SpawnPlayer(gameState)
	if err != nil {
		log.Println("Connection rejected:", err)
		conn.Close()
		return
	}

	log.Printf(">>> NEW PLAYER CONNECTED! ID: %d <<<", newUser.ID)
	debug.LogGameState(gameState, "PLAYER_JOINED")

	go func() {
		for msg := range newUser.Send {
			if err := conn.WriteJSON(msg); err != nil {
				break
			}
		}
	}()

	// Otteniamo il settore corretto associato al giocatore
	gameState.StateMutex.RLock()
	player := gameState.Players[uint32(newUser.ID)]
	gameState.StateMutex.RUnlock()

	initPayload := models.ServerResponse{
		Type: "INIT_MAP",
		Payload: map[string]interface{}{
			"player_id": newUser.ID,
			"sector": map[string]interface{}{
				"x_offset": player.SectorX,
				"y_offset": player.SectorY,
				"size":     gameState.SectorSize,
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

	HandleCommands(gameState, conn, newUser)
}