package main

import (
	"fmt"
	"strings"
)

type StringIntMap struct {
	data map[string]int
}

func NewStringIntMap() *StringIntMap {
	return &StringIntMap{
		data: make(map[string]int),
	}
}

func (s *StringIntMap) Add(key string, value int) {
	s.data[key] = value
}

func (s *StringIntMap) Remove(key string) {
	delete(s.data, key)
}

func (s *StringIntMap) Copy() map[string]int {
	newMap := make(map[string]int, len(s.data))
	for k, v := range s.data {
		newMap[k] = v
	}
	return newMap
}

func (s *StringIntMap) Exists(key string) bool {
	_, ok := s.data[key]
	return ok
}

func (s *StringIntMap) Get(key string) (int, bool) {
	value, exists := s.data[key]
	return value, exists
}
func printHeader(title string) {
	fmt.Printf("\n%s\n", title)
	fmt.Println(strings.Repeat("-", len(title)))
}

func main() {
	m := NewStringIntMap()

	printHeader("Add")
	m.Add("a", 1)
	m.Add("b", 2)
	m.Add("c", 3)
	m.Add("d", 4)
	m.Add("e", 5)
	m.Add("f", 6)
	m.Add("g", 7)
	m.Add("h", 8)
	m.Add("i", 9)

	printHeader("Get")
	if v, ok := m.Get("a"); ok {
		fmt.Println("a:", v)
	}

	printHeader("Exists")
	fmt.Println("Exists 'aaa':", m.Exists("aaa"))

	printHeader("Copy")
	c := m.Copy()

	printHeader("Remove")
	m.Remove("a")
	fmt.Println(c["a"] != 0)
}
