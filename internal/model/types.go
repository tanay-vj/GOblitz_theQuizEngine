package model

import "time"

// Answer represents a single submission from a user
type Answer struct {
	UserID      string    `json:"user_id"`
	IsCorrect   bool      `json:"is_correct"`
	SubmittedAt time.Time `json:"submitted_at"`
	ClientTime  time.Time `json:"client_time"`
}

// GameStats holds the metrics for the current game round
type GameStats struct {
	TotalRequests int
	CorrectCount  int
	WinnerID      string
	Duration      time.Duration
}
