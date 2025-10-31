package main

import (
	"reflect"
	"testing"
)

func TestDifferenceStrings(t *testing.T) {
	tests := []struct {
		name   string
		slice1 []string
		slice2 []string
		want   []string
	}{
		{
			name:   "Базовый пример из задания",
			slice1: []string{"apple", "banana", "cherry", "date", "43", "lead", "gno1"},
			slice2: []string{"banana", "date", "fig"},
			want:   []string{"apple", "cherry", "43", "lead", "gno1"},
		},
		{
			name:   "Пустой второй слайс",
			slice1: []string{"apple", "banana", "cherry"},
			slice2: []string{},
			want:   []string{"apple", "banana", "cherry"},
		},
		{
			name:   "Пустой первый слайс",
			slice1: []string{},
			slice2: []string{"apple", "banana"},
			want:   []string{},
		},
		{
			name:   "Оба слайса пустые",
			slice1: []string{},
			slice2: []string{},
			want:   []string{},
		},
		{
			name:   "Все элементы совпадают",
			slice1: []string{"apple", "banana", "cherry"},
			slice2: []string{"apple", "banana", "cherry"},
			want:   []string{},
		},
		{
			name:   "Нет общих элементов",
			slice1: []string{"apple", "banana", "cherry"},
			slice2: []string{"dog", "cat", "bird"},
			want:   []string{"apple", "banana", "cherry"},
		},
		{
			name:   "Дубликаты в первом слайсе",
			slice1: []string{"apple", "banana", "apple", "cherry"},
			slice2: []string{"banana"},
			want:   []string{"apple", "apple", "cherry"},
		},
		{
			name:   "Дубликаты во втором слайсе",
			slice1: []string{"apple", "banana", "cherry"},
			slice2: []string{"banana", "banana", "date"},
			want:   []string{"apple", "cherry"},
		},
		{
			name:   "Один элемент в каждом слайсе",
			slice1: []string{"apple"},
			slice2: []string{"banana"},
			want:   []string{"apple"},
		},
		{
			name:   "Числа как строки",
			slice1: []string{"1", "2", "3", "4", "5"},
			slice2: []string{"2", "4"},
			want:   []string{"1", "3", "5"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := differenceStrings(tt.slice1, tt.slice2)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("differenceStrings() = %v, want %v", got, tt.want)
			}
		})
	}
}
