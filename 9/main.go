package main

import (
	"fmt"
	"math"
)

func main() {
	c1 := make(chan uint8)
	n := 5
	go func() {
		for i := 0; i < n; i++ {
			c1 <- uint8(i)
		}
		close(c1)
	}()
	c2 := Conveyor(c1)

	for res := range c2 {
		fmt.Println(res)
	}
}

func Conveyor(in chan uint8) chan float64 {
	out := make(chan float64)

	go func() {
		for v := range in {
			newV := float64(v)
			res := math.Pow(newV, 3)
			out <- res
		}
		close(out)
	}()
	return out
}
