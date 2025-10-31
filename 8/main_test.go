package main

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestSemaforBasic(t *testing.T) {
	s := NewSemafor()
	s.Add(3)

	done := make(chan bool)

	go func() {
		time.Sleep(100 * time.Millisecond)
		s.Done()
	}()

	go func() {
		time.Sleep(200 * time.Millisecond)
		s.Done()
	}()

	go func() {
		time.Sleep(300 * time.Millisecond)
		s.Done()
	}()

	go func() {
		s.Wait()
		done <- true
	}()

	select {
	case <-done:

	case <-time.After(1 * time.Second):
		t.Fatal("Wait() не разблокировался")
	}
}

func TestSemaforSingleGoroutine(t *testing.T) {
	s := NewSemafor()
	s.Add(1)

	go func() {
		time.Sleep(100 * time.Millisecond)
		s.Done()
	}()

	done := make(chan bool)
	go func() {
		s.Wait()
		done <- true
	}()

	select {
	case <-done:

	case <-time.After(500 * time.Millisecond):
		t.Fatal("Wait() не разблокировался для одной горутины")
	}
}

func TestSemaforManyGoroutines(t *testing.T) {
	s := NewSemafor()
	count := 100
	s.Add(count)

	for i := 0; i < count; i++ {
		go func() {
			time.Sleep(10 * time.Millisecond)
			s.Done()
		}()
	}

	done := make(chan bool)
	go func() {
		s.Wait()
		done <- true
	}()

	select {
	case <-done:

	case <-time.After(2 * time.Second):
		t.Fatal("Wait() не разблокировался для 100 горутин")
	}
}

func TestSemaforReuse(t *testing.T) {
	s := NewSemafor()

	s.Add(2)
	go func() {
		time.Sleep(50 * time.Millisecond)
		s.Done()
	}()
	go func() {
		time.Sleep(100 * time.Millisecond)
		s.Done()
	}()
	s.Wait()

	s.Add(2)
	go func() {
		time.Sleep(50 * time.Millisecond)
		s.Done()
	}()
	go func() {
		time.Sleep(100 * time.Millisecond)
		s.Done()
	}()

	done := make(chan bool)
	go func() {
		s.Wait()
		done <- true
	}()

	select {
	case <-done:
	case <-time.After(500 * time.Millisecond):
		t.Fatal("Wait() не разблокировался при переиспользовании")
	}
}

func TestSemaforConcurrentAddDone(t *testing.T) {
	s := NewSemafor()
	var counter int32

	s.Add(10)

	for i := 0; i < 10; i++ {
		go func() {
			atomic.AddInt32(&counter, 1)
			time.Sleep(50 * time.Millisecond)
			s.Done()
		}()
	}

	s.Wait()

	if atomic.LoadInt32(&counter) != 10 {
		t.Errorf("Ожидалось 10 горутин, выполнено %d", counter)
	}
}

func TestSemaforMultipleWaiters(t *testing.T) {
	s := NewSemafor()
	s.Add(3)

	done1 := make(chan bool)
	done2 := make(chan bool)

	go func() {
		s.Wait()
		done1 <- true
	}()

	go func() {
		s.Wait()
		done2 <- true
	}()

	go func() {
		time.Sleep(100 * time.Millisecond)
		s.Done()
	}()

	go func() {
		time.Sleep(200 * time.Millisecond)
		s.Done()
	}()

	go func() {
		time.Sleep(300 * time.Millisecond)
		s.Done()
	}()

	timeout := time.After(1 * time.Second)

	select {
	case <-done1:
	case <-timeout:
		t.Fatal("Первый Wait() не разблокировался")
	}

	select {
	case <-done2:
	case <-timeout:
		t.Fatal("Второй Wait() не разблокировался")
	}
}

func TestSemaforAddMultipleTimes(t *testing.T) {
	s := NewSemafor()

	s.Add(2)
	s.Add(3)

	for i := 0; i < 5; i++ {
		go func() {
			time.Sleep(50 * time.Millisecond)
			s.Done()
		}()
	}

	done := make(chan bool)
	go func() {
		s.Wait()
		done <- true
	}()

	select {
	case <-done:

	case <-time.After(1 * time.Second):
		t.Fatal("Wait() не разблокировался после множественных Add")
	}
}

func TestSemaforPanicOnNegativeCounter(t *testing.T) {
	s := NewSemafor()
	s.Add(1)
	s.Done()

	defer func() {
		if r := recover(); r == nil {
			t.Error("Ожидалась паника при вызове Done() с нулевым счётчиком")
		}
	}()

	s.Done()
}

func TestSemaforZeroCounter(t *testing.T) {
	s := NewSemafor()
	s.Add(0)

	done := make(chan bool)
	go func() {
		s.Add(1)
		s.Done()
		done <- true
	}()

	s.Wait()
	<-done
}
