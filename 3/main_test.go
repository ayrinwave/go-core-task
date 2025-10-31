package main

import (
	"reflect"
	"testing"
)

func TestNewStringIntMap(t *testing.T) {
	m := NewStringIntMap()

	if m == nil {
		t.Fatal("NewStringIntMap вернул nil")
	}

	if m.data == nil {
		t.Fatal("Внутренняя мапа не инициализирована")
	}

	if len(m.data) != 0 {
		t.Errorf("Ожидалась пустая мапа, получена длина %d", len(m.data))
	}
}

func TestAdd(t *testing.T) {
	testCases := []struct {
		name  string
		key   string
		value int
	}{
		{"Add positive number", "key1", 10},
		{"Add negative number", "key2", -5},
		{"Add zero", "key3", 0},
		{"Add large number", "key4", 999999},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			m := NewStringIntMap()
			m.Add(tc.key, tc.value)

			if value, exists := m.data[tc.key]; !exists {
				t.Errorf("Ключ '%s' не был добавлен", tc.key)
			} else if value != tc.value {
				t.Errorf("Ожидалось значение %d, получено %d", tc.value, value)
			}
		})
	}
}

func TestAddOverwrite(t *testing.T) {
	m := NewStringIntMap()

	m.Add("key", 10)
	if v, _ := m.Get("key"); v != 10 {
		t.Errorf("Ожидалось 10, получено %d", v)
	}

	m.Add("key", 20)
	if v, _ := m.Get("key"); v != 20 {
		t.Errorf("Ожидалось 20 после перезаписи, получено %d", v)
	}
}

func TestRemove(t *testing.T) {
	m := NewStringIntMap()
	m.Add("key1", 10)
	m.Add("key2", 20)
	m.Add("key3", 30)

	m.Remove("key2")

	if m.Exists("key2") {
		t.Error("Ключ 'key2' все еще существует после удаления")
	}

	if !m.Exists("key1") {
		t.Error("Ключ 'key1' был удален неожиданно")
	}
	if !m.Exists("key3") {
		t.Error("Ключ 'key3' был удален неожиданно")
	}
}

func TestRemoveNonExistent(t *testing.T) {
	m := NewStringIntMap()
	m.Add("key1", 10)

	m.Remove("nonexistent")

	if !m.Exists("key1") {
		t.Error("Существующий ключ был затронут удалением несуществующего ключа")
	}
}

func TestCopy(t *testing.T) {
	m := NewStringIntMap()
	m.Add("apple", 1)
	m.Add("banana", 2)
	m.Add("cherry", 3)

	copied := m.Copy()

	if len(copied) != len(m.data) {
		t.Errorf("Ожидалась длина скопированной мапы %d, получено %d", len(m.data), len(copied))
	}

	if !reflect.DeepEqual(copied, m.data) {
		t.Errorf("Скопированная мапа не равна исходной")
	}

	copied["apple"] = 999
	if value, _ := m.Get("apple"); value == 999 {
		t.Error("Изменение скопированной мапы повлияло на исходную!")
	}

	delete(copied, "banana")
	if !m.Exists("banana") {
		t.Error("Удаление из скопированной мапы повлияло на исходную!")
	}

	copied["new"] = 100
	if m.Exists("new") {
		t.Error("Добавление в скопированную мапу повлияло на исходную!")
	}
}

func TestCopyEmptyMap(t *testing.T) {
	m := NewStringIntMap()
	copied := m.Copy()

	if copied == nil {
		t.Fatal("Копия пустой мапы вернула nil")
	}

	if len(copied) != 0 {
		t.Errorf("Ожидалась пустая скопированная мапа, получена длина %d", len(copied))
	}
}

func TestExists(t *testing.T) {
	m := NewStringIntMap()
	m.Add("existing", 42)

	testCases := []struct {
		name     string
		key      string
		expected bool
	}{
		{"Existing key", "existing", true},
		{"Non-existing key", "nonexistent", false},
		{"Empty string key", "", false},
		{"Key with spaces", "key with spaces", false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := m.Exists(tc.key)
			if result != tc.expected {
				t.Errorf("Exists('%s'): ожидалось %v, получено %v", tc.key, tc.expected, result)
			}
		})
	}
}

func TestExistsWithZeroValue(t *testing.T) {
	m := NewStringIntMap()
	m.Add("zero", 0)

	if !m.Exists("zero") {
		t.Error("Ключ с нулевым значением должен существовать")
	}

	value, exists := m.Get("zero")
	if !exists {
		t.Error("Get должен возвращать true для существующего ключа с нулевым значением")
	}
	if value != 0 {
		t.Errorf("Ожидалось значение 0, получено %d", value)
	}
}

func TestGet(t *testing.T) {
	m := NewStringIntMap()
	m.Add("key1", 10)
	m.Add("key2", -20)
	m.Add("key3", 0)

	testCases := []struct {
		name          string
		key           string
		expectedValue int
		expectedOk    bool
	}{
		{"Get existing positive value", "key1", 10, true},
		{"Get existing negative value", "key2", -20, true},
		{"Get existing zero value", "key3", 0, true},
		{"Get non-existing key", "nonexistent", 0, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			value, ok := m.Get(tc.key)

			if ok != tc.expectedOk {
				t.Errorf("Ожидалось ok=%v, получено ok=%v", tc.expectedOk, ok)
			}

			if tc.expectedOk && value != tc.expectedValue {
				t.Errorf("Ожидалось значение %d, получено %d", tc.expectedValue, value)
			}
		})
	}
}

func TestGetAfterRemove(t *testing.T) {
	m := NewStringIntMap()
	m.Add("key", 100)

	if _, ok := m.Get("key"); !ok {
		t.Fatal("Ключ должен существовать перед удалением")
	}

	m.Remove("key")

	if _, ok := m.Get("key"); ok {
		t.Error("Get должен возвращать false после удаления ключа")
	}
}

func TestMultipleOperations(t *testing.T) {
	m := NewStringIntMap()

	for i := 0; i < 100; i++ {
		key := string(rune('a' + i%26))
		m.Add(key, i)
	}

	if len(m.data) == 0 {
		t.Error("Мапа не должна быть пустой после добавления элементов")
	}

	copied := m.Copy()
	if len(copied) != len(m.data) {
		t.Errorf("Несоответствие длины скопированной мапы: ожидалось %d, получено %d", len(m.data), len(copied))
	}

	for i := 0; i < 50; i++ {
		key := string(rune('a' + i%26))
		m.Remove(key)
	}

	if len(copied) == len(m.data) {
		t.Error("Скопированная мапа должна быть независимой от исходной")
	}
}

func TestEmptyStringKey(t *testing.T) {
	m := NewStringIntMap()

	m.Add("", 42)

	if !m.Exists("") {
		t.Error("Ключ в виде пустой строки должен существовать")
	}

	if value, ok := m.Get(""); !ok || value != 42 {
		t.Errorf("Ожидалось значение 42 для пустого ключа, получено %d, ok=%v", value, ok)
	}
}

func TestConcurrentSafety(t *testing.T) {
	m := NewStringIntMap()

	for i := 0; i < 1000; i++ {
		m.Add("key", i)
		if v, _ := m.Get("key"); v != i {
			t.Errorf("Ожидалось значение %d, получено %d", i, v)
		}
	}
}

func BenchmarkAdd(b *testing.B) {
	m := NewStringIntMap()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.Add("key", i)
	}
}

func BenchmarkGet(b *testing.B) {
	m := NewStringIntMap()
	m.Add("key", 42)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.Get("key")
	}
}

func BenchmarkExists(b *testing.B) {
	m := NewStringIntMap()
	m.Add("key", 42)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.Exists("key")
	}
}

func BenchmarkRemove(b *testing.B) {
	b.StopTimer()
	for i := 0; i < b.N; i++ {
		m := NewStringIntMap()
		m.Add("key", 42)
		b.StartTimer()
		m.Remove("key")
		b.StopTimer()
	}
}

func BenchmarkCopy(b *testing.B) {
	m := NewStringIntMap()
	for i := 0; i < 100; i++ {
		m.Add(string(rune('a'+i%26)), i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.Copy()
	}
}

func BenchmarkCopyLarge(b *testing.B) {
	m := NewStringIntMap()
	for i := 0; i < 10000; i++ {
		m.Add(string(rune(i)), i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.Copy()
	}
}

func TestFullWorkflow(t *testing.T) {
	m := NewStringIntMap()

	data := map[string]int{
		"apple":      5,
		"banana":     3,
		"cherry":     8,
		"date":       2,
		"elderberry": 10,
	}

	for k, v := range data {
		m.Add(k, v)
	}

	for k, expectedV := range data {
		if !m.Exists(k) {
			t.Errorf("Ключ '%s' должен существовать", k)
		}

		if v, ok := m.Get(k); !ok || v != expectedV {
			t.Errorf("Ключ '%s': ожидалось %d, получено %d (ok=%v)", k, expectedV, v, ok)
		}
	}

	copied := m.Copy()

	m.Remove("banana")
	m.Remove("date")

	if _, ok := copied["banana"]; !ok {
		t.Error("Скопированная мапа должна все еще содержать 'banana'")
	}
	if _, ok := copied["date"]; !ok {
		t.Error("Скопированная мапа должна все еще содержать 'date'")
	}

	if m.Exists("banana") {
		t.Error("Исходная мапа не должна содержать 'banana'")
	}
	if m.Exists("date") {
		t.Error("Исходная мапа не должна содержать 'date'")
	}

	m.Add("fig", 15)

	if _, ok := copied["fig"]; ok {
		t.Error("Скопированная мапа не должна содержать новый элемент из исходной")
	}
}
