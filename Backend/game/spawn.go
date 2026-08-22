package game

import (
	"errors"
	"fmt"
	"math/rand"
	"time"

	"backend/models"
)

type point struct {
	X int
	Y int
}

// SpawnPlayer registers a new player account and places their Castle and initial Villager.
func SpawnPlayer(gameState *models.Game) (*models.User, error) {
	gameState.StateMutex.Lock()
	defer gameState.StateMutex.Unlock()

	emptySpots := findEmptySpots(gameState.WorldMap)
	if len(emptySpots) == 0 {
		return nil, errors.New("map is full")
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	spot := emptySpots[rng.Intn(len(emptySpots))]

	// 1. Assign a unique Player User ID
	gameState.NextID++
	userID := gameState.NextID

	// 2. Plant the Castle using the Entity ID pool
	gameState.NextEntityID++
	castleEntityID := gameState.NextEntityID

	gameState.WorldMap.Grid[spot.Y][spot.X].Entity = &models.Entity{
		ID:        castleEntityID,
		Type:      models.TypePlayer,
		OwnerID:   userID,
		Inventory: models.Resources{},
	}

	// 3. Spawn initial Villager owned by this player
	spawnInitialVillager(gameState.WorldMap, spot.X, spot.Y, userID, gameState)

	// 4. Create the User session profile
	newUser := &models.User{
		ID:       userID,
		Username: fmt.Sprintf("Player %d", userID),
		X:        spot.X,
		Y:        spot.Y,
		Wallet: models.Resources{
			Wood:  0,
			Stone: 0,
			Gold:  100,
		},
		Send: make(chan models.ServerResponse, 256),
	}

	gameState.Users = append(gameState.Users, newUser)
	return newUser, nil
}
