package main

import (
	"database/sql"
	"log"
	"net/http"

	"github.com/labstack/echo/v4"
	_ "github.com/lib/pq"
)

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func main() {
	// game := models.Game{
	// 	WorldMap: models.NewMap(10, 10),
	// }

	// fmt.Println("Game initialized")
	// fmt.Printf("Map size: %dx%d\n", game.WorldMap.Width, game.WorldMap.Height)

	db, err := sql.Open("postgres", "host=localhost port=5432 user=postgres dbname=mydb password=secret sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	e := echo.New()

	e.GET("/api/users", func(c echo.Context) error {
		rows, err := db.Query("SELECT id, name FROM users")
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{
				"error": err.Error(),
			})
		}
		defer rows.Close()
		var users []User
		for rows.Next() {
			var u User
			if err := rows.Scan(&u.ID, &u.Name); err != nil {
				return err
			}
			users = append(users, u)
		}

		return c.JSON(http.StatusOK, users)
	})

	e.Logger.Fatal(e.Start(":8080"))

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
