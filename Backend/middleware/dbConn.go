package middleware

import (
	"database/sql" // Sostituisci con il tipo reale se usi GORM o altro
	"log"
)

// DBConn raggruppa la connessione al database e l'errore
type DBConn struct {
	DB  *sql.DB
	Err error
}

// senza usare i puntatori di go dovrai creare comunque
// una copia in piu della struttura contenente il puntatore

// In Go, tutto viene passato per valore (cioè per copia). Quando fai uscire una struct da una funzione, Go ne crea una copia nello stack (o nell'heap) per passarla al chiamante.
// passare 8 byte di puntatore è meglio per questa ragione

// NewDBConn esegue l'inizializzazione
// - Return: ritorna una struct DBConn
func NewDBConn() *DBConn {
	var conn DBConn // conn è un VALORE (una copia fisica della struct nello stack)

	//conn = InitDB() // Stai cercando di metterci dentro un INDIRIZZO DI MEMORIA

	// Dereferenziazione diretta del risultato di InitDB()
	conn = *InitDB()

	if conn.Err != nil {
		log.Fatalf("Errore critico durante l'inizializzazione del database: %v", conn.Err)
	}

	log.Println("Database connesso con successo.")
	// Dereferenzia il valore ritornando il suo puntatore
	return (&conn)
}
