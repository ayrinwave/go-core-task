package main

import (
	"fmt"
	"math/rand"
	"strings"
	"time"
)

func printHeader(title string) {
	fmt.Printf("\n%s\n", title)
	fmt.Println(strings.Repeat("-", len(title)))
}

func GenerateRandomSlice(size int) []int {
	rand.Seed(time.Now().UnixNano())
	slice := make([]int, size)
	for i := 0; i < size; i++ {
		slice[i] = rand.Intn(100)
	}
	return slice
}

func sliceExample(originalSlice []int) []int {
	slice := []int{}
	for _, v := range originalSlice {
		if v%2 == 0 {
			slice = append(slice, v)
		}
	}
	return slice
}

func addElements(originalSlice []int, num int) []int {
	newSlice := make([]int, len(originalSlice), cap(originalSlice))
	copy(newSlice, originalSlice)
	return append(newSlice, num)
}

func copySlice(originalSlice []int) []int {
	newSlice := make([]int, len(originalSlice), cap(originalSlice))
	copy(newSlice, originalSlice)
	return newSlice
}

func removeElement(originalSlice []int, index int) ([]int, error) {
	if index < 0 || index >= len(originalSlice) {
		return nil, fmt.Errorf("index out of range")
	}

	newSlice := make([]int, 0, len(originalSlice)-1)
	newSlice = append(newSlice, originalSlice[:index]...)
	newSlice = append(newSlice, originalSlice[index+1:]...)
	return newSlice, nil
}

func main() {
	printHeader("Original Slice")
	originalSlice := GenerateRandomSlice(10)
	fmt.Println("Original slice:", originalSlice)

	printHeader("Slice Example")
	f1 := sliceExample(originalSlice)
	fmt.Println("sliceExample:", f1)

	printHeader("Add Elements")
	n := 55
	f2 := addElements(originalSlice, n)
	fmt.Println("addElements:", f2)

	printHeader("Copy Slice")
	f3 := copySlice(originalSlice)
	fmt.Println("copySlice:", f3)

	printHeader("Remove Elements")
	index := 5
	f4, err := removeElement(originalSlice, index)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println("removeElement:", f4)

}
