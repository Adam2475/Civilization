package debug

import (
	"log"
	"os"

	"backend/models"
)

var (
	file   *os.File
	logger *log.Logger
)

func InitLogger() {
	var err error

	// 1. Create the "logs" directory if it doesn't exist (0755 permissions)
	err = os.MkdirAll("logs", 0755)
	if err != nil {
		log.Fatalf("Failed to create logs directory: %v", err)
	}

	// 2. Open the file inside the new logs directory
	file, err = os.OpenFile("logs/debug.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0666)
	if err != nil {
		log.Fatalf("Failed to open debug log: %v", err)
	}

	// ---------------------------------------------------------
	// NEW: Redirect all standard log output to the debug.log file
	// ---------------------------------------------------------
	log.SetOutput(file)

	logger = log.New(file, "[STATE] ", log.Ldate|log.Ltime|log.Lmicroseconds)
	logger.Println("--- NEW GAME SESSION STARTED ---")

	//file.Sync()
}

// LogGameState writes a summary of the current game state when a specific event occurs.
func LogGameState(game *models.Game, event string) {
	if logger == nil || file == nil {
		return
	}

	game.StateMutex.Lock()
	// usersCount := len(game.Users)
	// currentTick := game.Tick
	game.StateMutex.Unlock()

	logger.Printf("[%s] Tick: %d | Map Size: %dx%d | Active Users: %d\n",
		event, // What caused this log to trigger?
		// currentTick,
		game.WorldMap.Width,
		game.WorldMap.Height,
		// usersCount,
	)

	file.Sync()
}

func Close() {
	if file != nil {
		logger.Println("--- GAME SESSION ENDED ---")
		file.Close()
	}
}
