Multi-Player XandO (Go + Vue)

A real-time, web-based Tic-Tac-Toe game built with a Golang backend and a Vue.js 3 frontend. This project demonstrates how to synchronize game state between two different clients using a centralized server.
The Tech Stack

    Backend: Go (Standard library + Gorilla WebSockets)

    Frontend: Vue.js 3 (Composition API)

    Communication: WebSockets for real-time, bi-directional updates.

🏗️ Project Structure

The project is organized as a monorepo for ease of development:
Plaintext

tictactoe-project/
├── backend/    # Go server (Game logic & WebSocket handling)
└── frontend/   # Vue 3 Application (UI & Client-side state)

How it Works
1. Server Authority
The Go backend acts as the "Source of Truth." To prevent cheating or state desync, the frontend does not decide if a move is valid; it simply sends the "intent" to the server.

2. The Game Loop
Connection: Two players connect via WebSockets. The server assigns the first to connect as "X" and the second as "O".
Interaction: When a player clicks a cell, a JSON payload (e.g., {"index": 4}) is sent to the Go server.
Validation: The server checks:
        Is it that player's turn?
        Is the cell empty?
        Is there already a winner?
Broadcast: If the move is valid, the server updates the master board and broadcasts the new state to all connected clients.
Reactivity: Vue receives the updated state and automatically re-renders the grid.

Getting Started
Prerequisites
    Go (v1.18+)
    Node.js (v16+)

Installation & Running

1. Start the Backend
cd backend
go mod tidy
go run main.go
The server will start on http://localhost:8080

2. Start the Frontend
cd frontend
npm install
npm run dev
The UI will be available at http://localhost:5173


Future Improvements

    [ ] Add a "Reset Game" button.

    [ ] Implementation of a "Play against AI" mode.

    [ ] Score tracking across multiple rounds.
