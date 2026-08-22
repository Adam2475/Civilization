package main

import (
	"backend/middleware"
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

	if err := network.StartServer(db); err != nil {
		log.Fatal(err)
	}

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
