package main

import (
	"math/rand"
	"testing"
	"time"
)

func TestGenerateRandNum(t *testing.T) {
	rand.Seed(time.Now().UnixNano())

	tests := []struct {
		name    string
		maxNums int
		min     int
		max     int
	}{
		{
			name:    "Базовый случай 100 чисел от 0 до 1000",
			maxNums: 100,
			min:     0,
			max:     1000,
		},
		{
			name:    "Малый диапазон",
			maxNums: 50,
			min:     1,
			max:     10,
		},
		{
			name:    "Одно число",
			maxNums: 1,
			min:     0,
			max:     100,
		},
		{
			name:    "Отрицательные числа",
			maxNums: 30,
			min:     -50,
			max:     50,
		},
		{
			name:    "Диапазон из одного числа",
			maxNums: 20,
			min:     5,
			max:     5,
		},
		{
			name:    "Большое количество чисел",
			maxNums: 1000,
			min:     0,
			max:     100,
		},
		{
			name:    "Ноль чисел",
			maxNums: 0,
			min:     0,
			max:     100,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := GenerateRandNum(tt.maxNums, tt.min, tt.max)

			count := 0
			for num := range c {
				count++

				if num < tt.min || num > tt.max {
					t.Errorf("Число %d вне диапазона [%d, %d]", num, tt.min, tt.max)
				}
			}

			if count != tt.maxNums {
				t.Errorf("Получено %d чисел, ожидалось %d", count, tt.maxNums)
			}
		})
	}
}

func TestGenerateRandNumChannelClosed(t *testing.T) {
	rand.Seed(time.Now().UnixNano())

	c := GenerateRandNum(5, 0, 10)

	for range c {
	}

	val, ok := <-c
	if ok {
		t.Errorf("Канал не закрыт, получено значение: %d", val)
	}
}

func TestGenerateRandNumConcurrency(t *testing.T) {
	rand.Seed(time.Now().UnixNano())

	c1 := GenerateRandNum(50, 0, 100)
	c2 := GenerateRandNum(50, 0, 100)
	c3 := GenerateRandNum(50, 0, 100)

	done := make(chan bool, 3)

	go func() {
		count := 0
		for range c1 {
			count++
		}
		if count != 50 {
			t.Errorf("c1: получено %d чисел, ожидалось 50", count)
		}
		done <- true
	}()

	go func() {
		count := 0
		for range c2 {
			count++
		}
		if count != 50 {
			t.Errorf("c2: получено %d чисел, ожидалось 50", count)
		}
		done <- true
	}()

	go func() {
		count := 0
		for range c3 {
			count++
		}
		if count != 50 {
			t.Errorf("c3: получено %d чисел, ожидалось 50", count)
		}
		done <- true
	}()

	<-done
	<-done
	<-done
}

func TestGenerateRandNumDistribution(t *testing.T) {
	rand.Seed(time.Now().UnixNano())

	min, max := 1, 10
	c := GenerateRandNum(1000, min, max)

	frequency := make(map[int]int)
	for num := range c {
		frequency[num]++
	}

	expectedNumbers := max - min + 1
	if len(frequency) < expectedNumbers/2 {
		t.Errorf("Слишком мало уникальных чисел: %d из %d возможных",
			len(frequency), expectedNumbers)
	}
}
