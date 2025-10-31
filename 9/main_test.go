package main

import (
	"testing"
)

func TestConveyorBasic(t *testing.T) {
	in := make(chan uint8)

	go func() {
		for i := 0; i < 5; i++ {
			in <- uint8(i)
		}
		close(in)
	}()

	out := Conveyor(in)

	expected := []float64{0, 1, 8, 27, 64}
	got := []float64{}

	for v := range out {
		got = append(got, v)
	}

	if len(got) != len(expected) {
		t.Fatalf("Получено %d значений, ожидалось %d", len(got), len(expected))
	}

	for i := range expected {
		if got[i] != expected[i] {
			t.Errorf("got[%d] = %.2f, expected %.2f", i, got[i], expected[i])
		}
	}
}

func TestConveyorSingleValue(t *testing.T) {
	in := make(chan uint8)

	go func() {
		in <- uint8(3)
		close(in)
	}()

	out := Conveyor(in)

	expected := 27.0

	result := <-out

	if result != expected {
		t.Errorf("Получено %.2f, ожидалось %.2f", result, expected)
	}

	_, ok := <-out
	if ok {
		t.Error("Канал должен быть закрыт")
	}
}

func TestConveyorEmpty(t *testing.T) {
	in := make(chan uint8)

	go func() {
		close(in)
	}()

	out := Conveyor(in)

	count := 0
	for range out {
		count++
	}

	if count != 0 {
		t.Errorf("Ожидался пустой результат, получено %d значений", count)
	}
}

func TestConveyorLargeNumbers(t *testing.T) {
	in := make(chan uint8)

	go func() {
		in <- uint8(10)
		in <- uint8(20)
		in <- uint8(255)
		close(in)
	}()

	out := Conveyor(in)

	expected := []float64{1000, 8000, 16581375}
	got := []float64{}

	for v := range out {
		got = append(got, v)
	}

	if len(got) != len(expected) {
		t.Fatalf("Получено %d значений, ожидалось %d", len(got), len(expected))
	}

	for i := range expected {
		if got[i] != expected[i] {
			t.Errorf("got[%d] = %.0f, expected %.0f", i, got[i], expected[i])
		}
	}
}

func TestConveyorZero(t *testing.T) {
	in := make(chan uint8)

	go func() {
		in <- uint8(0)
		close(in)
	}()

	out := Conveyor(in)

	result := <-out

	if result != 0 {
		t.Errorf("0³ должен быть 0, получено %.2f", result)
	}
}

func TestConveyorMultipleValues(t *testing.T) {
	in := make(chan uint8)
	n := 100

	go func() {
		for i := 0; i < n; i++ {
			in <- uint8(i % 256)
		}
		close(in)
	}()

	out := Conveyor(in)

	count := 0
	for range out {
		count++
	}

	if count != n {
		t.Errorf("Ожидалось %d значений, получено %d", n, count)
	}
}

func TestConveyorCorrectCubeCalculation(t *testing.T) {
	testCases := []struct {
		input    uint8
		expected float64
	}{
		{1, 1},
		{2, 8},
		{3, 27},
		{4, 64},
		{5, 125},
		{10, 1000},
	}

	for _, tc := range testCases {
		in := make(chan uint8, 1)
		in <- tc.input
		close(in)

		out := Conveyor(in)
		result := <-out

		if result != tc.expected {
			t.Errorf("Для %d³: получено %.0f, ожидалось %.0f", tc.input, result, tc.expected)
		}
	}
}

func TestConveyorChannelClosesCorrectly(t *testing.T) {
	in := make(chan uint8)

	go func() {
		for i := 0; i < 5; i++ {
			in <- uint8(i)
		}
		close(in)
	}()

	out := Conveyor(in)

	count := 0
	for range out {
		count++
	}

	val, ok := <-out
	if ok {
		t.Errorf("Канал должен быть закрыт, но получено значение: %.2f", val)
	}

	if count != 5 {
		t.Errorf("Ожидалось 5 значений, получено %d", count)
	}
}

func TestConveyorSequentialOrder(t *testing.T) {
	in := make(chan uint8)

	go func() {
		for i := 1; i <= 5; i++ {
			in <- uint8(i)
		}
		close(in)
	}()

	out := Conveyor(in)

	previous := -1.0
	for v := range out {
		if v <= previous {
			t.Errorf("Порядок нарушен: %.0f идёт после %.0f", v, previous)
		}
		previous = v
	}
}

func TestConveyorTypeConversion(t *testing.T) {
	in := make(chan uint8)

	go func() {
		in <- uint8(2)
		close(in)
	}()

	out := Conveyor(in)
	result := <-out

	if _, ok := interface{}(result).(float64); !ok {
		t.Error("Результат должен быть типа float64")
	}

	if result != 8.0 {
		t.Errorf("2³ = 8.0, получено %.2f", result)
	}
}
