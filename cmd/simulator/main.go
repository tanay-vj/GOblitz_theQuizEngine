package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"sync"
	"time"
)

const (
	ServerURL  = "http://localhost:8080/submit"
	TotalUsers = 1000
)

type Answer struct {
	UserID     string    `json:"user_id"`
	IsCorrect  bool      `json:"is_correct"`
	ClientTime time.Time `json:"client_time"`
}

func main() {
	fmt.Printf("Starting simulation with %d users...\n", TotalUsers)

	var wg sync.WaitGroup
	wg.Add(TotalUsers)

	start := time.Now()

	for i := 0; i < TotalUsers; i++ {
		userID := fmt.Sprintf("user_%d", i)
		go func(id string) {
			defer wg.Done()
			simulateUser(id)
		}(userID)
	}

	wg.Wait()
	fmt.Printf("Simulation finished in %v\n", time.Since(start))
}

func simulateUser(userID string) {
	// 1. Random Delay: Sleep for random duration between 10ms and 10000ms (10s)
	time.Sleep(time.Duration(rand.Intn(10000)) * time.Millisecond)

	// 2. Random Answer: Decide if answer is correct (2% chance)
	ans := Answer{
		UserID:     userID,
		IsCorrect:  rand.Intn(50) == 0,
		ClientTime: time.Now(),
	}

	// 3. Send POST request to ServerURL
	jsonData, _ := json.Marshal(ans)
	resp, err := http.Post(ServerURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Printf("Error sending request for %s: %v\n", userID, err)
		return
	}
	resp.Body.Close()
}
