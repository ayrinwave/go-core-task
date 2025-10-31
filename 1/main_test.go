package main

import (
	"reflect"
	"testing"
)

func TestGetTypes(t *testing.T) {
	types := GetNumType(42, 42, 42, 3.14, "Golang", true, complex64(1+2i))

	expected := map[string]string{
		"numDecimal":     "int",
		"numOctal":       "int",
		"numHexadecimal": "int",
		"pi":             "float64",
		"name":           "string",
		"isActive":       "bool",
		"complexNum":     "complex64",
	}

	if !reflect.DeepEqual(types, expected) {
		t.Errorf("Ожидался тип %v, получен %v", expected, types)
	}
}

func TestGetTypesWithDifferentValues(t *testing.T) {
	types := GetNumType(100, 0, -50)

	if len(types) != 3 {
		t.Errorf("Ожидалось 3 типа, получено %d", len(types))
	}

	if types["numDecimal"] != "int" {
		t.Errorf("Ожидалось 'int', получено '%s'", types["numDecimal"])
	}
}

func TestConvertToStrings(t *testing.T) {
	result := AllToString(42, 42, 42, 3.14, "Golang", true, 1+2i)
	expected := []string{"42", "42", "42", "3.14", "Golang", "true", "(1+2i)"}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Ожидалось %v, получено %v", expected, result)
	}
}

func TestConvertToStringsWithZeroValues(t *testing.T) {
	result := AllToString(0, 0, 0, 0.0, "", false, 0+0i)
	expected := []string{"0", "0", "0", "0", "", "false", "(0+0i)"}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Ожидалось %v, получено %v", expected, result)
	}
}

func TestConvertToStringsWithNegativeValues(t *testing.T) {
	result := AllToString(-10, -10, -10, -2.5, "Test", false, -3-4i)
	expected := []string{"-10", "-10", "-10", "-2.5", "Test", "false", "(-3-4i)"}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Ожидалось %v, получено %v", expected, result)
	}
}

func TestJoinStrings(t *testing.T) {
	testCases := []struct {
		name     string
		input    []string
		expected string
	}{
		{
			name:     "Multiple strings",
			input:    []string{"42", "42", "42", "3.14", "Golang", "true", "(1+2i)"},
			expected: "4242423.14Golangtrue(1+2i)",
		},
		{
			name:     "Empty slice",
			input:    []string{},
			expected: "",
		},
		{
			name:     "Single string",
			input:    []string{"Hello"},
			expected: "Hello",
		},
		{
			name:     "Two strings",
			input:    []string{"Go", "lang"},
			expected: "Golang",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := JoinStrings(tc.input)
			if result != tc.expected {
				t.Errorf("Ожидалось '%s', получено '%s'", tc.expected, result)
			}
		})
	}
}

func TestStringToRune(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected []rune
	}{
		{
			name:     "ASCII string",
			input:    "Hello",
			expected: []rune{'H', 'e', 'l', 'l', 'o'},
		},
		{
			name:     "Numbers",
			input:    "123",
			expected: []rune{'1', '2', '3'},
		},
		{
			name:     "Empty string",
			input:    "",
			expected: []rune{},
		},
		{
			name:     "Unicode characters",
			input:    "Привет",
			expected: []rune{'П', 'р', 'и', 'в', 'е', 'т'},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := StringToRune(tc.input)
			if !reflect.DeepEqual(result, tc.expected) {
				t.Errorf("Ожидалось %v, получено %v", tc.expected, result)
			}
		})
	}
}

func TestAddSalt(t *testing.T) {
	testCases := []struct {
		name     string
		runes    []rune
		salt     string
		expected []rune
	}{
		{
			name:     "Even length runes",
			runes:    []rune{'a', 'b', 'c', 'd'},
			salt:     "XX",
			expected: []rune{'a', 'b', 'X', 'X', 'c', 'd'},
		},
		{
			name:     "Odd length runes",
			runes:    []rune{'a', 'b', 'c'},
			salt:     "X",
			expected: []rune{'a', 'X', 'b', 'c'},
		},
		{
			name:     "Empty runes",
			runes:    []rune{},
			salt:     "SALT",
			expected: []rune{'S', 'A', 'L', 'T'},
		},
		{
			name:     "Single rune",
			runes:    []rune{'a'},
			salt:     "X",
			expected: []rune{'X', 'a'},
		},
		{
			name:     "Real salt go-2024",
			runes:    []rune{'a', 'b', 'c', 'd', 'e', 'f'},
			salt:     "go-2024",
			expected: []rune{'a', 'b', 'c', 'g', 'o', '-', '2', '0', '2', '4', 'd', 'e', 'f'},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := AddSalt(tc.runes, tc.salt)
			if !reflect.DeepEqual(result, tc.expected) {
				t.Errorf("Ожидалось %v, получено %v", tc.expected, result)
			}
		})
	}
}

func TestHashRunes(t *testing.T) {
	testCases := []struct {
		name     string
		runes    []rune
		expected string
	}{
		{
			name:     "String 'hello'",
			runes:    []rune("hello"),
			expected: "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824",
		},
		{
			name:     "Empty runes",
			runes:    []rune{},
			expected: "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
		},
		{
			name:     "String 'abc'",
			runes:    []rune("abc"),
			expected: "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := HashRunes(tc.runes)
			if result != tc.expected {
				t.Errorf("Ожидался хэш %s, получен %s", tc.expected, result)
			}
		})
	}
}

func TestHashRunesLength(t *testing.T) {
	runes := []rune("test data")
	hash := HashRunes(runes)

	if len(hash) != 64 {
		t.Errorf("Ожидалась длина хэша 64, получено %d", len(hash))
	}
}

func TestHashRunesConsistency(t *testing.T) {
	runes := []rune("consistent data")

	hash1 := HashRunes(runes)
	hash2 := HashRunes(runes)

	if hash1 != hash2 {
		t.Errorf("Хэши не совпадают: %s != %s", hash1, hash2)
	}
}

func TestHashRunesDifferentInput(t *testing.T) {
	runes1 := []rune("data1")
	runes2 := []rune("data2")

	hash1 := HashRunes(runes1)
	hash2 := HashRunes(runes2)

	if hash1 == hash2 {
		t.Errorf("Разные входные данные произвели одинаковый хэш: %s", hash1)
	}
}

func TestFullPipeline(t *testing.T) {
	numDecimal := 42
	numOctal := 042
	numHexadecimal := 0x2A
	pi := 3.14
	name := "Golang"
	isActive := true
	complexNum := complex64(1 + 2i)

	types := GetNumType(numDecimal, numOctal, numHexadecimal, pi, name, isActive, complexNum)
	if len(types) != 7 {
		t.Errorf("Ожидалось 7 типов, получено %d", len(types))
	}

	strings := AllToString(numDecimal, numOctal, numHexadecimal, pi, name, isActive, complexNum)
	if len(strings) != 7 {
		t.Errorf("Ожидалось 7 строк, получено %d", len(strings))
	}

	joined := JoinStrings(strings)
	if joined == "" {
		t.Error("Объединенная строка пуста")
	}

	runes := StringToRune(joined)
	if len(runes) == 0 {
		t.Error("Слайс рун пуст")
	}

	salt := "go-2024"
	runesWithSalt := AddSalt(runes, salt)
	if len(runesWithSalt) != len(runes)+len(salt) {
		t.Errorf("Ожидалась длина %d, получено %d", len(runes)+len(salt), len(runesWithSalt))
	}

	hash := HashRunes(runesWithSalt)
	if len(hash) != 64 {
		t.Errorf("Ожидалась длина хэша 64, получено %d", len(hash))
	}
}

func BenchmarkConvertToStrings(b *testing.B) {
	for i := 0; i < b.N; i++ {
		AllToString(42, 42, 42, 3.14, "Golang", true, 1+2i)
	}
}

func BenchmarkJoinStrings(b *testing.B) {
	strings := []string{"42", "42", "42", "3.14", "Golang", "true", "(1+2i)"}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		JoinStrings(strings)
	}
}

func BenchmarkAddSalt(b *testing.B) {
	runes := []rune("42424243.14Golangtrue(1+2i)")
	salt := "go-2024"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		AddSalt(runes, salt)
	}
}

func BenchmarkHashRunes(b *testing.B) {
	runes := []rune("42424243.14Golangtrue(1+2i)")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		HashRunes(runes)
	}
}

func BenchmarkFullPipeline(b *testing.B) {
	for i := 0; i < b.N; i++ {
		strings := AllToString(42, 42, 42, 3.14, "Golang", true, 1+2i)
		joined := JoinStrings(strings)
		runes := StringToRune(joined)
		runesWithSalt := AddSalt(runes, "go-2024")
		HashRunes(runesWithSalt)
	}
}
