package main

import (
	"fmt"
	"sync"
	"time"
)

type Semafor struct {
	counter int
	c       chan struct{}
	mu      sync.Mutex
}

func main() {
	s := NewSemafor()

	s.Add(3)

	go func() {
		fmt.Println("Горутина 1 работает")
		time.Sleep(1 * time.Second)
		s.Done()
		fmt.Println("Горутина 1 завершена")
	}()

	go func() {
		fmt.Println("Горутина 2 работает")
		time.Sleep(2 * time.Second)
		s.Done()
		fmt.Println("Горутина 2 завершена")
	}()

	go func() {
		fmt.Println("Горутина 3 работает")
		time.Sleep(3 * time.Second)
		s.Done()
		fmt.Println("Горутина 3 завершена")
	}()

	s.Wait()
	fmt.Println("Коннец")
}

func NewSemafor() *Semafor {
	return &Semafor{
		c: make(chan struct{}),
	}
}

func (s *Semafor) Add(delta int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.counter += delta
}

func (s *Semafor) Done() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.counter <= 0 {
		panic("negative counter")
	}

	s.counter--
	if s.counter == 0 {
		close(s.c)
		s.c = make(chan struct{})
	}
}

func (s *Semafor) Wait() {
	<-s.c
}
