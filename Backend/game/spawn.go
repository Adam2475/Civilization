package game

import (
	"errors"
	"fmt"
	"math/rand"
	"time"

	"backend/models"
)

// SpawnPlayer registers a new player account and places their Castle and initial Villagers/Resources.
func SpawnPlayer(gameState *models.Game) (*models.User, error) {
	gameState.StateMutex.Lock()
	defer gameState.StateMutex.Unlock()

	emptySpots := findEmptySpots(gameState.WorldMap)
	if len(emptySpots) == 0 {
		return nil, errors.New("map is full")
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	spot := emptySpots[rng.Intn(len(emptySpots))]

	// 1. Assign a unique Player User ID (int)
	gameState.NextID++
	userID := int(gameState.NextID)

	// 2. Plant the Town Center using the Building model
	gameState.NextEntityID++
	tcID := int(gameState.NextEntityID)

	// Creiamo il Town Center usando il modello ufficiale (richiede uint32 per ID e OwnerID)
	townCenter := models.NewBuilding(uint32(tcID), uint32(userID), models.TownCenter, spot.X, spot.Y)

	// Registriamo l'occupazione delle tessere per il Town Center (ingombro 3x3)
	for dx := 0; dx < townCenter.Width; dx++ {
		for dy := 0; dy < townCenter.Height; dy++ {
			tileX := spot.X + dx
			tileY := spot.Y + dy
			if tileX < gameState.WorldMap.Width && tileY < gameState.WorldMap.Height {
				gameState.WorldMap.Tiles[tileY][tileX].Entity = &models.Entity{
					ID:      tcID,
					Type:    models.TypePlayer, // Costante EntityType (1) per il giocatore/edificio principale
					OwnerID: userID,
				}
			}
		}
	}

	// 3. Spawn multiple initial Villagers around the starting point
	villagerOffsets := []struct{ dx, dy float32 }{
		{-1.5, -1.5}, {1.5, -1.5}, {-1.5, 1.5}, {1.5, 1.5},
	}
	for _, off := range villagerOffsets {
		spawnInitialVillager(gameState.WorldMap, int(float32(spot.X)+off.dx), int(float32(spot.Y)+off.dy), userID, gameState)
	}

	// 4. Spawn local resources (Trees) around the player base
	resourceOffsets := []struct{ dx, dy int }{
		{-3, -3}, {-3, -2}, {3, -3}, {3, -2},
	}
	for _, offset := range resourceOffsets {
		rx := spot.X + offset.dx
		ry := spot.Y + offset.dy

		// Verifica che le coordinate rientrino nei confini della mappa
		if rx >= 0 && rx < gameState.WorldMap.Width && ry >= 0 && ry < gameState.WorldMap.Height {
			gameState.NextEntityID++
			resID := int(gameState.NextEntityID)

			// Aggiungi l'entità risorsa alla tile usando TypeTree (2)
			gameState.WorldMap.Tiles[ry][rx].Entity = &models.Entity{
				ID:             resID,
				Type:           models.TypeTree, // Costante EntityType (2) per l'albero
				OwnerID:        0,               // Neutrale
				ResourceAmount: 100,
			}
		}
	}

	// 5. Create the User session profile
	newUser := &models.User{
		ID:       userID,
		Username: fmt.Sprintf("Player %d", userID),
		X:        spot.X,
		Y:        spot.Y,
		Wallet: models.Resources{
			Wood:  200,
			Stone: 0,
			Gold:  100,
		},
		Send: make(chan models.ServerResponse, 256),
	}

	gameState.Users = append(gameState.Users, newUser)
	return newUser, nil
}
