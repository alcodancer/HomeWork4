package main

import (
	"fmt"
)

var gamer1 string
var gamer2 string
var chess_size = 8
var alphabet = []rune{'A', 'B', 'C', 'D', 'E', 'F', 'G', 'H'}
var figure_b1 = []rune{'♜', '♞', '♝', '♚', '♛', '♝', '♞', '♜'}
var figure_b2 = []rune{'♟', '♟', '♟', '♟', '♟', '♟', '♟', '♟'}
var figure_w1 = []rune{'♖', '♘', '♗', '♔', '♕', '♗', '♘', '♖'}
var figure_w2 = []rune{'♙', '♙', '♙', '♙', '♙', '♙', '♙', '♙'}

func main() {
	ask_questions()
	draw_desk()
}

func ask_questions() {
	fmt.Print("Как зовут первого игрока? ")
	fmt.Scan(&gamer1)

	fmt.Print("Как зовут второго игрока? ")
	fmt.Scan(&gamer2)

	fmt.Print("Какое будет размер игрового поля? ")
	fmt.Scan(&chess_size)
}

func draw_desk() {
	fmt.Println(gamer1)
	print_alphabet()
	for i := 1; i <= chess_size; i++ {
		fmt.Printf("%d ", i)
		if i == 1 {
			print_figure(figure_b1)
			fmt.Println("")
			continue
		}
		if i == 2 {
			print_figure(figure_b2)
			fmt.Println("")
			continue
		}
		if i == chess_size-1 {
			print_figure(figure_w2)
			fmt.Println("")
			continue
		}
		if i == chess_size {
			print_figure(figure_w1)
			fmt.Println("")
			continue
		}
		for j := 1; j <= chess_size; j++ {
			if j%2 == 0 && i%2 == 1 {

				fmt.Print("▒")
				fmt.Print("|")

			}
			if j%2 == 1 && i%2 == 1 {

				fmt.Print(" ")
				fmt.Print("|")

			}
			if j%2 == 1 && i%2 == 0 {
				fmt.Print("▒")
				fmt.Print("|")
			}
			if j%2 == 0 && i%2 == 0 {
				fmt.Print(" ")
				fmt.Print("|")
			}
		}
		fmt.Println("")
	}
	print_alphabet()
	fmt.Println(gamer2)
}

func print_figure(figure []rune) {
	for j := 1; j <= chess_size; j++ {
		k := j - 1
		if j > len(figure) {
			k = k - len(figure)
			fmt.Printf("%c", figure[k])
		}
		//fmt.Printf("%d", k)
		fmt.Printf("%c", figure[k])
		fmt.Print("|")
	}

}
func print_alphabet() {
	fmt.Printf("  ")
	for i := 1; i <= chess_size; i++ {
		k := i - 1
		if i > len(alphabet) {
			k = k - len(alphabet)
			fmt.Printf("%c", alphabet[k])
		}
		//fmt.Printf("%d", k)
		fmt.Printf("%c", alphabet[k])
		fmt.Print("|")
	}
	fmt.Println("")
}
