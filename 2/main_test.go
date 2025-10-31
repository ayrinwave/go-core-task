package main

import (
	"reflect"
	"testing"
)

func TestGenerateRandomSlice(t *testing.T) {
	testCases := []struct {
		name string
		size int
	}{
		{"Size 10", 10},
		{"Size 5", 5},
		{"Size 20", 20},
		{"Size 1", 1},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			slice := GenerateRandomSlice(tc.size)

			if len(slice) != tc.size {
				t.Errorf("Ожидалась длина %d, получено %d", tc.size, len(slice))
			}

			for i, v := range slice {
				if v < 0 || v >= 100 {
					t.Errorf("Элемент с индексом %d вне диапазона [0, 100): %d", i, v)
				}
			}
		})
	}
}

func TestSliceExample(t *testing.T) {
	testCases := []struct {
		name     string
		input    []int
		expected []int
	}{
		{
			name:     "Mixed numbers",
			input:    []int{1, 2, 3, 4, 5, 6},
			expected: []int{2, 4, 6},
		},
		{
			name:     "All even",
			input:    []int{2, 4, 6, 8},
			expected: []int{2, 4, 6, 8},
		},
		{
			name:     "All odd",
			input:    []int{1, 3, 5, 7},
			expected: []int{},
		},
		{
			name:     "Empty slice",
			input:    []int{},
			expected: []int{},
		},
		{
			name:     "With zero",
			input:    []int{0, 1, 2, 3},
			expected: []int{0, 2},
		},
		{
			name:     "Negative numbers",
			input:    []int{-4, -3, -2, -1, 0, 1, 2},
			expected: []int{-4, -2, 0, 2},
		},
		{
			name:     "Large numbers",
			input:    []int{100, 101, 102, 103},
			expected: []int{100, 102},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := sliceExample(tc.input)
			if !reflect.DeepEqual(result, tc.expected) {
				t.Errorf("Ожидалось %v, получено %v", tc.expected, result)
			}
		})
	}
}

func TestAddElements(t *testing.T) {
	testCases := []struct {
		name     string
		input    []int
		num      int
		expected []int
	}{
		{
			name:     "Add to non-empty slice",
			input:    []int{1, 2, 3},
			num:      4,
			expected: []int{1, 2, 3, 4},
		},
		{
			name:     "Add to empty slice",
			input:    []int{},
			num:      1,
			expected: []int{1},
		},
		{
			name:     "Add negative number",
			input:    []int{1, 2, 3},
			num:      -5,
			expected: []int{1, 2, 3, -5},
		},
		{
			name:     "Add zero",
			input:    []int{1, 2, 3},
			num:      0,
			expected: []int{1, 2, 3, 0},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			original := make([]int, len(tc.input))
			copy(original, tc.input)

			result := addElements(tc.input, tc.num)

			if !reflect.DeepEqual(result, tc.expected) {
				t.Errorf("Ожидалось %v, получено %v", tc.expected, result)
			}

			if !reflect.DeepEqual(tc.input, original) {
				t.Errorf("Исходный слайс был изменен! Ожидалось %v, получено %v", original, tc.input)
			}
		})
	}
}

func TestCopySlice(t *testing.T) {
	testCases := []struct {
		name  string
		input []int
	}{
		{
			name:  "Non-empty slice",
			input: []int{1, 2, 3, 4, 5},
		},
		{
			name:  "Empty slice",
			input: []int{},
		},
		{
			name:  "Single element",
			input: []int{42},
		},
		{
			name:  "With negative numbers",
			input: []int{-1, -2, 3, 4},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			copied := copySlice(tc.input)

			if len(copied) != len(tc.input) {
				t.Errorf("Ожидалась длина %d, получено %d", len(tc.input), len(copied))
			}

			if !reflect.DeepEqual(copied, tc.input) {
				t.Errorf("Скопированный слайс не равен исходному. Ожидалось %v, получено %v", tc.input, copied)
			}

			if len(copied) > 0 {
				copied[0] = 999
				if len(tc.input) > 0 && tc.input[0] == 999 {
					t.Error("Изменение копии повлияло на исходный слайс!")
				}
			}
		})
	}
}

func TestRemoveElement(t *testing.T) {
	testCases := []struct {
		name        string
		input       []int
		index       int
		expected    []int
		expectError bool
	}{
		{
			name:        "Remove from middle",
			input:       []int{1, 2, 3, 4, 5},
			index:       2,
			expected:    []int{1, 2, 4, 5},
			expectError: false,
		},
		{
			name:        "Remove first element",
			input:       []int{1, 2, 3},
			index:       0,
			expected:    []int{2, 3},
			expectError: false,
		},
		{
			name:        "Remove last element",
			input:       []int{1, 2, 3},
			index:       2,
			expected:    []int{1, 2},
			expectError: false,
		},
		{
			name:        "Remove from single element slice",
			input:       []int{42},
			index:       0,
			expected:    []int{},
			expectError: false,
		},
		{
			name:        "Invalid index (negative)",
			input:       []int{1, 2, 3},
			index:       -1,
			expected:    nil,
			expectError: true,
		},
		{
			name:        "Invalid index (too large)",
			input:       []int{1, 2, 3},
			index:       10,
			expected:    nil,
			expectError: true,
		},
		{
			name:        "Invalid index (equal to length)",
			input:       []int{1, 2, 3},
			index:       3,
			expected:    nil,
			expectError: true,
		},
		{
			name:        "Remove from two elements",
			input:       []int{10, 20},
			index:       1,
			expected:    []int{10},
			expectError: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			original := make([]int, len(tc.input))
			copy(original, tc.input)

			result, err := removeElement(tc.input, tc.index)

			if tc.expectError {
				if err == nil {
					t.Error("Ожидалась ошибка, но получено nil")
				}
				if result != nil {
					t.Errorf("Ожидался nil результат при ошибке, получено %v", result)
				}
			} else {
				if err != nil {
					t.Errorf("Неожиданная ошибка: %v", err)
				}
				if !reflect.DeepEqual(result, tc.expected) {
					t.Errorf("Ожидалось %v, получено %v", tc.expected, result)
				}
			}

			if !reflect.DeepEqual(tc.input, original) {
				t.Errorf("Исходный слайс был изменен! Ожидалось %v, получено %v", original, tc.input)
			}
		})
	}
}

func TestRemoveElementErrorMessage(t *testing.T) {
	slice := []int{1, 2, 3}

	_, err := removeElement(slice, -1)
	if err == nil {
		t.Error("Ожидалась ошибка для отрицательного индекса")
	}
	if err.Error() != "index out of range" {
		t.Errorf("Ожидалось сообщение об ошибке 'index out of range', получено '%s'", err.Error())
	}

	_, err = removeElement(slice, 10)
	if err == nil {
		t.Error("Ожидалась ошибка для индекса вне диапазона")
	}
}

func BenchmarkGenerateRandomSlice(b *testing.B) {
	for i := 0; i < b.N; i++ {
		GenerateRandomSlice(100)
	}
}

func BenchmarkSliceExample(b *testing.B) {
	slice := GenerateRandomSlice(100)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sliceExample(slice)
	}
}

func BenchmarkAddElements(b *testing.B) {
	slice := GenerateRandomSlice(100)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		addElements(slice, 42)
	}
}

func BenchmarkCopySlice(b *testing.B) {
	slice := GenerateRandomSlice(1000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		copySlice(slice)
	}
}

func BenchmarkRemoveElement(b *testing.B) {
	slice := GenerateRandomSlice(100)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		removeElement(slice, 50)
	}
}

func TestFullPipeline(t *testing.T) {
	original := GenerateRandomSlice(10)
	if len(original) != 10 {
		t.Fatalf("Ожидалась длина слайса 10, получено %d", len(original))
	}

	evens := sliceExample(original)
	for _, v := range evens {
		if v%2 != 0 {
			t.Errorf("sliceExample вернул нечетное число: %d", v)
		}
	}

	withAdded := addElements(original, 100)
	if len(withAdded) != len(original)+1 {
		t.Errorf("Ожидалась длина %d, получено %d", len(original)+1, len(withAdded))
	}

	copied := copySlice(original)
	if !reflect.DeepEqual(copied, original) {
		t.Error("Копия не равна оригиналу")
	}
	copied[0] = 999
	if original[0] == 999 {
		t.Error("Копия не является независимой")
	}

	if len(original) > 5 {
		removed, err := removeElement(original, 5)
		if err != nil {
			t.Errorf("Неожиданная ошибка: %v", err)
		}
		if len(removed) != len(original)-1 {
			t.Errorf("Ожидалась длина %d, получено %d", len(original)-1, len(removed))
		}
	}
}
