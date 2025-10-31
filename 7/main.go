package main

import (
	"fmt"
	"sync"
)

func main() {
	c1 := make(chan int)
	c2 := make(chan int)
	c3 := make(chan int)

	go func() {
		for i := 0; i <= 10; i++ {
			c1 <- i
		}
		close(c1)
	}()

	go func() {
		for i := 11; i <= 20; i++ {
			c2 <- i
		}
		close(c2)
	}()

	go func() {
		for i := 21; i <= 30; i++ {
			c3 <- i
		}
		close(c3)
	}()

	res := Merge(c1, c2, c3)

	for v := range res {
		fmt.Println(v)
	}
}

func Merge(in ...chan int) chan int {
	out := make(chan int)
	wg := sync.WaitGroup{}

	wg.Add(len(in))
	for _, i := range in {
		go func(c chan int) {
			defer wg.Done()
			for v := range c {
				out <- v
			}
		}(i)
	}
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}
