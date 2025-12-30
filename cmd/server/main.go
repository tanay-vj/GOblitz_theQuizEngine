package main

import (
	"fmt"
	"log"
	"net/http"

	"game-project/internal/api"
	"game-project/internal/game"
)

func main() {
	fmt.Println("Server is starting...")

	// 1. Create the Engine
	engine := game.NewEngine()

	// 2. Start the Engine Loop in the background
	// We use 'go' keyword to run this in a separate thread (goroutine)
	// so it doesn't block the main thread.
	go engine.StartLoop()

	// 3. Create the API Handler
	handler := api.NewHandler(engine)

	// 4. Register Routes
	http.HandleFunc("/submit", handler.SubmitAnswer)

	// 5. Start Server
	fmt.Println("Server starting on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
