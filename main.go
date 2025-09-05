// Package main provides an example application demonstrating the usage of the lexorank package.
// This package implements LexoRank algorithm for ordering items in a sortable list.
package main

import (
	"fmt"
	"lexorank/lexorank"
)

// main is the entry point of the application.
// Currently contains commented example code showing how to use lexorank for sorting.
func main() {
	fmt.Println("LexoRank Example Application")
	fmt.Println("---------------------------")
	fmt.Println(lexorank.FirstRank("0"))
	fmt.Println(lexorank.NextRank("0|A"))
	fmt.Println(lexorank.PrevRank("0|B"))
	fmt.Println(lexorank.BetweenRanks("0|A", "0|C"))
	fmt.Println(lexorank.BetweenRanks("", "0|Z"))
	fmt.Println(lexorank.BetweenRanks("0|AB", ""))
}
