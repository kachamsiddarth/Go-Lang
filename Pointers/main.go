package main

import "fmt"

func main() {
	// store the memory addess of any val

	// &x -> address of x (makes a pointer)
	// *p -> deref (go to that address and read/write)
	//Just relate it to the C programming prointers

	score := 10
	fmt.Println("before:", score)

	addScore(&score)
	fmt.Println("after:", score)
}

func addScore(score *int) {

	*score = *score + 5

}
