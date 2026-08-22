package main

import (
	"backend/game"
	"backend/middleware"
	"backend/models"
	"backend/network"
	"log"

	_ "github.com/lib/pq"
)

func main() {

	////////////////////////////
	// DATABASE HANDSHAKE
	////////////////////////////

	db, err := middleware.InitDB()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	////////////////////////////////
	// START THE NETWORK SERVER
	////////////////////////////////

	gameState := game.SetupGame()

	// Start the server in a listener goroutine
	network.StartServer(gameState, ":8080")
	models.NewMap(10, 10)

	//////////////
	// MAIN LOOP
	//////////////
	for {
		/////////////////
		// RENDER PHASE
		/////////////////

		///////////////////
		// BROADCAST PHASE
		///////////////////

		/////////////////
		// UPDATE PHASE
		/////////////////

		/////////////////
		// TICK RATE
		/////////////////
		break
	}
}
