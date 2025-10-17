package main

import (
	"bufio"
	"fmt"
	"net/http"
	"os"
)

var board [3][3]string
var currentPlayer string = "X"

func main() {
	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/", fs)

	fmt.Println("Server running at http://localhost:8080")
	http.ListenAndServe(":8080", nil)
	initializeBoard()
	printBoard()

	for {
		playerMove()
		printBoard()
		if checkWin() {
			fmt.Printf("🎉 Player %s wins!\n", currentPlayer)
			break
		}
		if checkDraw() {
			fmt.Println("🤝 It's a draw!")
			break
		}
		switchPlayer()
	}
}

func initializeBoard() {
	for i := range board {
		for j := range board[i] {
			board[i][j] = " "
		}
	}
}

func printBoard() {
	fmt.Println("\nCurrent board:")
	for i, row := range board {
		fmt.Printf(" %s | %s | %s\n", row[0], row[1], row[2])
		if i < 2 {
			fmt.Println("---+---+---")
		}
	}
	fmt.Println()
}

func playerMove() {
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Printf("Player %s, enter your move (row and column: 1-3, e.g. 1 2): ", currentPlayer)
		var row, col int
		_, err := fmt.Scanf("%d %d\n", &row, &col)
		if err != nil || row < 1 || row > 3 || col < 1 || col > 3 {
			fmt.Println("❌ Invalid input! Please enter two numbers between 1 and 3.")
			reader.ReadString('\n') // clear input buffer
			continue
		}
		if board[row-1][col-1] == " " {
			board[row-1][col-1] = currentPlayer
			break
		} else {
			fmt.Println("⚠️ Spot already taken! Choose another.")
		}
	}
}

func checkWin() bool {
	for i := 0; i < 3; i++ {
		if board[i][0] == currentPlayer && board[i][1] == currentPlayer && board[i][2] == currentPlayer {
			return true
		}
		if board[0][i] == currentPlayer && board[1][i] == currentPlayer && board[2][i] == currentPlayer {
			return true
		}
	}
	if board[0][0] == currentPlayer && board[1][1] == currentPlayer && board[2][2] == currentPlayer {
		return true
	}
	if board[0][2] == currentPlayer && board[1][1] == currentPlayer && board[2][0] == currentPlayer {
		return true
	}
	return false
}

func checkDraw() bool {
	for _, row := range board {
		for _, cell := range row {
			if cell == " " {
				return false
			}
		}
	}
	return true
}

func switchPlayer() {
	if currentPlayer == "X" {
		currentPlayer = "O"
	} else {
		currentPlayer = "X"
	}
}
