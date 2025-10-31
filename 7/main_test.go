package main

import (
	"sort"
	"testing"
)

func TestMergeBasic(t *testing.T) {
	c1 := make(chan int)
	c2 := make(chan int)
	c3 := make(chan int)

	go func() {
		c1 <- 1
		c1 <- 2
		c1 <- 3
		close(c1)
	}()

	go func() {
		c2 <- 10
		c2 <- 20
		c2 <- 30
		close(c2)
	}()

	go func() {
		c3 <- 100
		c3 <- 200
		c3 <- 300
		close(c3)
	}()

	res := Merge(c1, c2, c3)

	expected := []int{1, 2, 3, 10, 20, 30, 100, 200, 300}
	got := []int{}

	for v := range res {
		got = append(got, v)
	}

	sort.Ints(got)
	sort.Ints(expected)

	if len(got) != len(expected) {
		t.Fatalf("Получено %d значений, ожидалось %d", len(got), len(expected))
	}

	for i := range expected {
		if got[i] != expected[i] {
			t.Errorf("got[%d] = %d, expected %d", i, got[i], expected[i])
		}
	}
}

func TestMergeOneChannel(t *testing.T) {
	c := make(chan int)

	go func() {
		c <- 1
		c <- 2
		c <- 3
		close(c)
	}()

	res := Merge(c)
	expected := []int{1, 2, 3}
	got := []int{}

	for v := range res {
		got = append(got, v)
	}

	sort.Ints(got)
	sort.Ints(expected)

	if len(got) != len(expected) {
		t.Fatalf("Получено %d значений, ожидалось %d", len(got), len(expected))
	}

	for i := range expected {
		if got[i] != expected[i] {
			t.Errorf("got[%d] = %d, expected %d", i, got[i], expected[i])
		}
	}
}

func TestMergeEmptyChannels(t *testing.T) {
	c1 := make(chan int)
	c2 := make(chan int)
	c3 := make(chan int)

	go func() {
		close(c1)
	}()

	go func() {
		close(c2)
	}()

	go func() {
		close(c3)
	}()

	res := Merge(c1, c2, c3)
	got := []int{}

	for v := range res {
		got = append(got, v)
	}

	if len(got) != 0 {
		t.Errorf("Ожидался пустой результат, получено %d значений", len(got))
	}
}

func TestMergeManyChannels(t *testing.T) {
	channels := make([]chan int, 10)
	expected := []int{}

	for i := 0; i < 10; i++ {
		channels[i] = make(chan int)
		go func(ch chan int, start int) {
			for j := 0; j < 5; j++ {
				ch <- start + j
			}
			close(ch)
		}(channels[i], i*10)

		for j := 0; j < 5; j++ {
			expected = append(expected, i*10+j)
		}
	}
	//
	res := Merge(channels...)
	got := []int{}

	for v := range res {
		got = append(got, v)
	}

	sort.Ints(got)
	sort.Ints(expected)

	if len(got) != len(expected) {
		t.Fatalf("Получено %d значений, ожидалось %d", len(got), len(expected))
	}

	for i := range expected {
		if got[i] != expected[i] {
			t.Errorf("got[%d] = %d, expected %d", i, got[i], expected[i])
		}
	}
}

func TestMergeDifferentSizes(t *testing.T) {
	c1 := make(chan int)
	c2 := make(chan int)
	c3 := make(chan int)

	go func() {
		c1 <- 1
		close(c1)
	}()

	go func() {
		c2 <- 10
		c2 <- 20
		c2 <- 30
		c2 <- 40
		c2 <- 50
		close(c2)
	}()

	go func() {
		c3 <- 100
		c3 <- 200
		close(c3)
	}()

	res := Merge(c1, c2, c3)
	expected := []int{1, 10, 20, 30, 40, 50, 100, 200}
	got := []int{}

	for v := range res {
		got = append(got, v)
	}

	sort.Ints(got)
	sort.Ints(expected)

	if len(got) != len(expected) {
		t.Fatalf("Получено %d значений, ожидалось %d", len(got), len(expected))
	}

	for i := range expected {
		if got[i] != expected[i] {
			t.Errorf("got[%d] = %d, expected %d", i, got[i], expected[i])
		}
	}
}

func TestMergeWithNegatives(t *testing.T) {
	c1 := make(chan int)
	c2 := make(chan int)

	go func() {
		c1 <- -1
		c1 <- -2
		c1 <- -3
		close(c1)
	}()

	go func() {
		c2 <- 1
		c2 <- 2
		c2 <- 3
		close(c2)
	}()

	res := Merge(c1, c2)
	expected := []int{-3, -2, -1, 1, 2, 3}
	got := []int{}

	for v := range res {
		got = append(got, v)
	}

	sort.Ints(got)
	sort.Ints(expected)

	if len(got) != len(expected) {
		t.Fatalf("Получено %d значений, ожидалось %d", len(got), len(expected))
	}

	for i := range expected {
		if got[i] != expected[i] {
			t.Errorf("got[%d] = %d, expected %d", i, got[i], expected[i])
		}
	}
}

func TestMergeChannelClosesCorrectly(t *testing.T) {
	c1 := make(chan int)
	c2 := make(chan int)

	go func() {
		c1 <- 1
		close(c1)
	}()

	go func() {
		c2 <- 2
		close(c2)
	}()

	res := Merge(c1, c2)

	count := 0
	for range res {
		count++
	}

	val, ok := <-res
	if ok {
		t.Errorf("Канал должен быть закрыт, но получено значение: %d", val)
	}

	if count != 2 {
		t.Errorf("Ожидалось 2 значения, получено %d", count)
	}
}
