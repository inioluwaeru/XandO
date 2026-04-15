package main

import (
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

type Game struct {
	Board   [9]string `json:"board"`
	IsXTurn bool      `json:"isXTurn"`
	Winner  string    `json:"winner"`
	Mu      sync.Mutex
	Players []*websocket.Conn
}

var game = Game{IsXTurn: true}

func main() {
	http.HandleFunc("/ws", handleConnections)
	fmt.Println("Server started on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func handleConnections(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Fatal(err)
	}

	game.Mu.Lock()
	if len(game.Players) >= 2 {
		game.Mu.Unlock()
		conn.Close()
		return
	}
	game.Players = append(game.Players, conn)
	game.Mu.Unlock()

	// Initial push to the new player
	broadcastState()

	for {
		var msg map[string]int
		err := conn.ReadJSON(&msg)
		if err != nil {
			break
		}

		processMove(conn, msg["index"])
	}
}

func processMove(conn *websocket.Conn, index int) {
	game.Mu.Lock()
	defer game.Mu.Unlock()

	// Determine player symbol
	symbol := "O"
	if conn == game.Players[0] {
		symbol = "X"
	}

	// Validate Move: Turn match, empty cell, and no winner yet
	if game.Winner == "" && game.Board[index] == "" {
		if (game.IsXTurn && symbol == "X") || (!game.IsXTurn && symbol == "O") {
			game.Board[index] = symbol
			game.IsXTurn = !game.IsXTurn
			checkWinner()
			broadcastState()
		}
	}
}

func checkWinner() {
	lines := [8][3]int{
		{0, 1, 2}, {3, 4, 5}, {6, 7, 8}, // Rows
		{0, 3, 6}, {1, 4, 7}, {2, 5, 8}, // Cols
		{0, 4, 8}, {2, 4, 6}, // Diagonals
	}
	for _, l := range lines {
		if game.Board[l[0]] != "" && game.Board[l[0]] == game.Board[l[1]] && game.Board[l[0]] == game.Board[l[2]] {
			game.Winner = game.Board[l[0]]
			return
		}
	}
}

func broadcastState() {
	for _, p := range game.Players {
		p.WriteJSON(&game)
	}
}
