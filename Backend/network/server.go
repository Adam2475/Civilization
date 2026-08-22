package network

// import (
// 	"backend/models"
// 	"database/sql"
// 	"encoding/json"
// 	"log"
// 	"net/http"
// )

// func StartServer(db *sql.DB) error {
// 	mux := http.NewServeMux()

// 	mux.HandleFunc("/api/users", func(w http.ResponseWriter, r *http.Request) {
// 		rows, err := db.Query("SELECT id, name FROM users")
// 		if err != nil {
// 			http.Error(w, "db query error", http.StatusInternalServerError)
// 			return
// 		}
// 		defer rows.Close()

// 		var users []models.User
// 		for rows.Next() {
// 			var u models.User
// 			if err := rows.Scan(&u.ID, &u.Name); err != nil {
// 				http.Error(w, "db scan error", http.StatusInternalServerError)
// 				return
// 			}
// 			users = append(users, u)
// 		}

// 		// Check for any errors encountered during iteration
// 		if err = rows.Err(); err != nil {
// 			http.Error(w, "db iteration error", http.StatusInternalServerError)
// 			return
// 		}

// 		w.Header().Set("Content-Type", "application/json")
// 		_ = json.NewEncoder(w).Encode(users)
// 	})

// 	serverAddr := ":8080"
// 	log.Println("listening on", serverAddr)
// 	return http.ListenAndServe(serverAddr, mux)
// }
