package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	maxNums := 100
	minimum := 0
	maximum := 1000

	rand.Seed(time.Now().UnixNano())
	c := GenerateRandNum(maxNums, minimum, maximum)
	for v := range c {
		fmt.Println(v)
	}
}

func GenerateRandNum(maxNums, min, max int) chan int {
	c := make(chan int)

	go func() {
		for i := 0; i < maxNums; i++ {
			c <- rand.Intn(max-min+1) + min
		}
		close(c)
	}()
	return c
}
