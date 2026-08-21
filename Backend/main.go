package main

import (
	"fmt"

	"backend/models"
)

func main() {
	game := models.Game{
		WorldMap: models.NewMap(10, 10),
	}

	fmt.Println("Game initialized")
	fmt.Printf("Map size: %dx%d\n", game.WorldMap.Width, game.WorldMap.Height)

	////////////////////////////////
	// START THE NETWORK SERVER
	////////////////////////////////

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
