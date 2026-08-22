// /*
//  * Implementa il server di coordinamento dei messaggi (Hub).
//  * Registra o disconnette i vari client di gioco e ridireziona i messaggi
//  * in arrivo in modalità broadcast o verso specifici giocatori (PlayerID).
//  */

package network

// import (
// 	"encoding/json"
// 	"log"
// 	"sync"
// )

// type Hub struct {
// 	clients    map[*Client]bool
// 	broadcast  chan []byte
// 	register   chan *Client
// 	unregister chan *Client
// 	mu         sync.Mutex

// 	OnMessageReceived func(playerID uint32, msgType string, rawPayload []byte)
// }

// func NewHub(onMessage func(uint32, string, []byte)) *Hub {
// 	return &Hub{
// 		clients:           make(map[*Client]bool),
// 		broadcast:         make(chan []byte),
// 		register:          make(chan *Client),
// 		unregister:        make(chan *Client),
// 		OnMessageReceived: onMessage,
// 	}
// }

// func (h *Hub) Run() {
// 	for {
// 		select {
// 		case client := <-h.register:
// 			h.mu.Lock()
// 			h.clients[client] = true
// 			h.mu.Unlock()
// 			log.Printf("Client WebSocket connected. Player ID: %d", client.PlayerID)
// 		case client := <-h.unregister:
// 			h.mu.Lock()
// 			if _, ok := h.clients[client]; ok {
// 				delete(h.clients, client)
// 				close(client.Send)
// 				log.Printf("Client WebSocket disconnected. Player ID: %d", client.PlayerID)
// 			}
// 			h.mu.Unlock()
// 		case message := <-h.broadcast:
// 			h.mu.Lock()
// 			for client := range h.clients {
// 				select {
// 				case client.Send <- message:
// 				default:
// 					close(client.Send)
// 					delete(h.clients, client)
// 				}
// 			}
// 			h.mu.Unlock()
// 		}
// 	}
// }

// func (h *Hub) BroadcastJSON(v interface{}) {
// 	data, err := json.Marshal(v)
// 	if err != nil {
// 		log.Printf("broadcast serialization error: %v", err)
// 		return
// 	}
// 	h.broadcast <- data
// }

// func (h *Hub) SendToPlayerJSON(playerID uint32, v interface{}) {
// 	h.mu.Lock()
// 	defer h.mu.Unlock()
// 	data, err := json.Marshal(v)
// 	if err != nil {
// 		log.Printf("player message serialization error: %v", err)
// 		return
// 	}
// 	for client := range h.clients {
// 		if client.PlayerID == playerID {
// 			select {
// 			case client.Send <- data:
// 			default:
// 				close(client.Send)
// 				delete(h.clients, client)
// 			}
// 			break
// 		}
// 	}
// }
