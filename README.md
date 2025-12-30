# 🚀 Go-Blitz: High-Concurrency Quiz Engine

A high-performance backend system built in **Go (Golang)** that simulates a "fastest-finger-first" game engine. It handles thousands of concurrent users, evaluates responses in real-time, and guarantees a single winner using thread-safe concurrency patterns.

## 🎯 Project Goal
To build a robust backend capable of handling **1,000+ concurrent requests** without race conditions, demonstrating mastery of Go's concurrency primitives.

## ✨ Key Features
*   **⚡ High Concurrency:** Spawns 1,000+ Goroutines to simulate real-world traffic load.
*   **🛡️ Race-Condition Free:** Uses `sync.Once` and `Channels` to ensure **exactly one winner** is declared, even if multiple correct answers arrive at the same microsecond.
*   **🛑 Graceful Shutdown:** Leverages `context.Context` to instantly cancel all processing once a winner is found, saving resources.
*   **📊 Real-Time Latency Tracking:** Measures and logs the exact network/processing latency for every request.
*   **🤖 Built-in Simulator:** Includes a CLI tool to spawn bot users with randomized network lag and answers.

## 🛠️ Tech Stack
*   **Language:** Go (1.21+)
*   **Architecture:** Standard Go Project Layout (`cmd/`, `internal/`)
*   **Concurrency:**
    *   `Goroutines` (for massive parallelism)
    *   `Channels` (for safe communication, Fan-In pattern)
    *   `sync.Once` (for atomic winner declaration)
    *   `context.WithCancel` (for signal propagation)

## 📂 Project Structure
```text
GameProject/
├── cmd/
│   ├── server/        # 🧠 The Game Engine & API
│   │   └── main.go
│   └── simulator/     # 🤖 The Load Testing Bot Army
│       └── main.go
├── internal/
│   ├── api/           # 🌐 HTTP Handlers
│   ├── game/          # ⚙️ Core Engine Logic (The Brain)
│   └── model/         # 📦 Shared Data Structures
└── go.mod
```

## 🏃‍♂️ How to Run

### 1. Start the Game Server
The server listens on port `8080` and waits for answers.
```bash
go run cmd/server/main.go
```

### 2. Unleash the Bots (Simulator)
Open a **new terminal** and run the simulator. This spawns 1,000 users who will flood the server with answers.
```bash
go run cmd/simulator/main.go
```

## 📸 Expected Output

**Server Terminal:**
You will see real-time logs showing the arrival of requests and the calculated latency.
```text
Server starting on :8080
User: user_452 | Network Latency: 12ms  | Answer: false
User: user_102 | Network Latency: 45ms  | Answer: false
User: user_899 | Network Latency: 48ms  | Answer: true
Winner is: user_899
```

**Simulator Terminal:**
```text
Starting simulation with 1000 users...
Simulation finished in 1.2s
```

## 🧠 Deep Dive: How it Works

1.  **The Fan-In Pattern:** All HTTP requests push data into a single buffered channel (`submissionChan`). This acts as a funnel, converting parallel HTTP requests into a serial stream for the engine.
2.  **The "Select" Statement:** The engine uses a `select` block to listen for either a new answer OR a cancellation signal.
3.  **Atomic Winner:** The `sync.Once` primitive ensures that the expensive "Winner Declaration" logic runs exactly once, preventing double-writes.
4.  **Context Cancellation:** As soon as a winner is found, `cancel()` is called. This closes the `ctx.Done()` channel, instantly notifying all other goroutines to stop working.

---
*Built with ❤️ and Go.*
