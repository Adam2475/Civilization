package main

import (
	"log"

	"backend/game"
	"backend/middleware"
	"backend/network"

	_ "github.com/lib/pq"
)

func main() {
	////////////////////////////
	// DATABASE HANDSHAKE
	////////////////////////////
	var dbConn *middleware.DBConn = middleware.NewDBConn()
	defer dbConn.DB.Close()
	log.Println("Database connesso con successo.")

	////////////////////////////////
	// SETUP GAME & MAP
	////////////////////////////////
	gameState := game.SetupGame()
	//models.NewMap(20, 20)

	////////////////////////////////
	// START THE NETWORK SERVER
	////////////////////////////////
	// Avvia il server di rete/websocket in una goroutine separata
	go network.StartServer(gameState, ":8080")
	log.Println("Server di rete avviato sulla porta :8080")

	//////////////////////////////
	// MAIN GAME LOOP
	//////////////////////////////
	// Avvia il loop principale di gioco (che gestisce tick e broadcast)
	game.RunGameLoop(gameState)
}
