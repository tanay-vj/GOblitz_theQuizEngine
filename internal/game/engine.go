package game

import (
	"context"
	"fmt"
	"game-project/internal/model"
	"sync"
	"time"
)

type GameEngine struct {
	// submissionChan is the "Mail Slot". Users drop answers here.
	submissionChan chan model.Answer

	// winner stores the UserID of the winner.
	winner string

	// once ensures we only close the game ONCE, even if multiple people win at the exact same nanosecond.
	once sync.Once

	// ctx and cancel are used to tell the rest of the app "Game Over, stop working".
	ctx    context.Context
	cancel context.CancelFunc
}

// NewEngine creates a new game engine
func NewEngine() *GameEngine {
	ctx, cancel := context.WithCancel(context.Background())
	return &GameEngine{
		submissionChan: make(chan model.Answer, 1000), // Buffer of 1000 to prevent blocking
		ctx:            ctx,
		cancel:         cancel,
	}
}

// SubmitAnswer is called by the API. It's non-blocking!
func (e *GameEngine) SubmitAnswer(ans model.Answer) {
	select {
	case <-e.ctx.Done():
		// Game is already over, ignore this answer
		return
	case e.submissionChan <- ans:
		// We successfully put the answer in the queue
		return
	}
}

// StartLoop is the "Person inside the room" processing the mail.
func (e *GameEngine) StartLoop() {
	for {
		select {
		case ans := <-e.submissionChan:
			// Calculate latency
			latency := time.Since(ans.ClientTime)
			fmt.Printf("User: %s | Network Latency: %v | Answer: %v\n",
				ans.UserID, latency, ans.IsCorrect)

			// We got an answer!
			if ans.IsCorrect {
				e.processWinner(ans.UserID)
				return // Stop the loop, we have a winner
			}
		case <-e.ctx.Done():
			return
		}
	}
}

func (e *GameEngine) processWinner(userID string) {
	e.once.Do(func() {
		e.winner = userID
		fmt.Printf("Winner is: %s\n", userID)
		e.cancel() // Cancel the context! This tells everyone "Game Over"
	})
}

func (e *GameEngine) GetWinner() string {
	return e.winner
}
