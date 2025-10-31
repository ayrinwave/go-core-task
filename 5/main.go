package main

import (
	"fmt"
)

func main() {
	a := []int{65, 3, 58, 678, 64}
	b := []int{64, 2, 3, 43}

	fmt.Println(NumCrossing(a, b))
}

func NumCrossing(a, b []int) (bool, []int) {

	m1 := make(map[int]bool)
	for _, v := range b {
		m1[v] = true
	}

	m2 := make(map[int]bool)
	for _, v := range a {
		if m1[v] {
			m2[v] = true
		}
	}

	newSlice := []int{}
	for k := range m2 {
		newSlice = append(newSlice, k)
	}

	return len(newSlice) > 0, newSlice
}
