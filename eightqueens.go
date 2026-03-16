package piscine

import "github.com/01-edu/z01"

func EightQueens() {
	var board [8]int
	solveEightQueens(&board, 0)
}

func solveEightQueens(board *[8]int, col int) {
	if col == 8 {
		printSolution(board)
		return
	}

	for row := 1; row <= 8; row++ {
		if isValid(board, col, row) {
			board[col] = row
			solveEightQueens(board, col+1)
		}
	}
}

func isValid(board *[8]int, col int, row int) bool {
	for prevCol := 0; prevCol < col; prevCol++ {
		prevRow := board[prevCol]

		if prevRow == row {
			return false
		}

		if col-prevCol == row-prevRow || col-prevCol == prevRow-row {
			return false
		}
	}
	return true
}

func printSolution(board *[8]int) {
	for col := 0; col < 8; col++ {
		z01.PrintRune(rune(board[col] + '0'))
	}
	z01.PrintRune('\n')
}
