package main

import "fmt"

func main() {
	slice1 := []string{"apple", "banana", "cherry", "date", "43", "lead", "gno1"}
	slice2 := []string{"banana", "date", "fig"}

	fmt.Println(differenceStrings(slice1, slice2))
}

func differenceStrings(slice1 []string, slice2 []string) []string {
	newSlice := []string{}
	isTrue := map[string]bool{}
	for _, v := range slice2 {
		isTrue[v] = true
	}
	for i := 0; i < len(slice1); i++ {
		if !isTrue[slice1[i]] {
			newSlice = append(newSlice, slice1[i])
		}
	}
	return newSlice
}
