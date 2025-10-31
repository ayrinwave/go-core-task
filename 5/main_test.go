package main

import (
	"reflect"
	"sort"
	"testing"
)

func equalSlices(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	aCopy := make([]int, len(a))
	bCopy := make([]int, len(b))
	copy(aCopy, a)
	copy(bCopy, b)
	sort.Ints(aCopy)
	sort.Ints(bCopy)
	return reflect.DeepEqual(aCopy, bCopy)
}

func TestNumCrossing(t *testing.T) {
	tests := []struct {
		name     string
		a        []int
		b        []int
		wantBool bool
		wantInts []int
	}{
		{
			name:     "Базовый пример из задания",
			a:        []int{65, 3, 58, 678, 64},
			b:        []int{64, 2, 3, 43},
			wantBool: true,
			wantInts: []int{64, 3},
		},
		{
			name:     "Нет пересечений",
			a:        []int{1, 2, 3},
			b:        []int{4, 5, 6},
			wantBool: false,
			wantInts: []int{},
		},
		{
			name:     "Все элементы пересекаются",
			a:        []int{1, 2, 3},
			b:        []int{1, 2, 3},
			wantBool: true,
			wantInts: []int{1, 2, 3},
		},
		{
			name:     "Одно пересечение",
			a:        []int{1, 2, 3},
			b:        []int{3, 4, 5},
			wantBool: true,
			wantInts: []int{3},
		},
		{
			name:     "Пустой первый слайс",
			a:        []int{},
			b:        []int{1, 2, 3},
			wantBool: false,
			wantInts: []int{},
		},
		{
			name:     "Пустой второй слайс",
			a:        []int{1, 2, 3},
			b:        []int{},
			wantBool: false,
			wantInts: []int{},
		},
		{
			name:     "Оба слайса пустые",
			a:        []int{},
			b:        []int{},
			wantBool: false,
			wantInts: []int{},
		},
		{
			name:     "Дубликаты в первом слайсе",
			a:        []int{1, 2, 2, 3, 3, 3},
			b:        []int{2, 3},
			wantBool: true,
			wantInts: []int{2, 3},
		},
		{
			name:     "Дубликаты во втором слайсе",
			a:        []int{1, 2, 3},
			b:        []int{2, 2, 2, 4, 4},
			wantBool: true,
			wantInts: []int{2},
		},
		{
			name:     "Дубликаты в обоих слайсах",
			a:        []int{1, 1, 2, 2, 3, 3},
			b:        []int{2, 2, 3, 3, 4, 4},
			wantBool: true,
			wantInts: []int{2, 3},
		},
		{
			name:     "Отрицательные числа",
			a:        []int{-1, -2, 3, 4},
			b:        []int{-2, -3, 4, 5},
			wantBool: true,
			wantInts: []int{-2, 4},
		},
		{
			name:     "Большие числа",
			a:        []int{1000000, 2000000, 3000000},
			b:        []int{2000000, 4000000},
			wantBool: true,
			wantInts: []int{2000000},
		},
		{
			name:     "Ноль в пересечении",
			a:        []int{0, 1, 2},
			b:        []int{0, 3, 4},
			wantBool: true,
			wantInts: []int{0},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotBool, gotInts := NumCrossing(tt.a, tt.b)

			if gotBool != tt.wantBool {
				t.Errorf("NumCrossing() bool = %v, ожидалось %v", gotBool, tt.wantBool)
			}

			if !equalSlices(gotInts, tt.wantInts) {
				t.Errorf("NumCrossing() ints = %v, ожидалось %v", gotInts, tt.wantInts)
			}
		})
	}
}
