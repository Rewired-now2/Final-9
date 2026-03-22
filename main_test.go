package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {

	data := generateRandomElements(0)
	if len(data) != 0 {
		t.Errorf("Ожидался пустой слайс, получили %d элементов", len(data))
	}

	data = generateRandomElements(1)
	if len(data) != 1 {
		t.Errorf("Ожидался слайс длиной 1, получили %d", len(data))
	}

	data = generateRandomElements(100)
	if len(data) != 100 {
		t.Errorf("Ожидался слайс длиной 100, получили %d", len(data))
	}
}

func TestMaximum(t *testing.T) {

	if max := maximum([]int{}); max != 0 {
		t.Errorf("Пустой слайс, ожидалось 0, получили %d", max)
	}
	if max := maximum([]int{98}); max != 98 {
		t.Errorf("Ожидалось 98, получили %d", max)
	}

	slice := []int{1, 5, 3, 9, 2}
	if max := maximum(slice); max != 9 {
		t.Errorf("Ожидалось 9, получили %d", max)
	}

	slice = []int{7, 7, 7, 7}
	if max := maximum(slice); max != 7 {
		t.Errorf("Ожидалось 7, получили %d", max)
	}
}

func TestMaxChunks(t *testing.T) {
	data := []int{1, 3, 7, 9, 2, 5, 8, 0, 4, 6}
	expected := maximum(data)
	result := maxChunks(data)

	if result != expected {
		t.Errorf("Ожидалось %d, получили %d", expected, result)
	}
	if result := maxChunks([]int{}); result != 0 {
		t.Errorf("Пустой слайс, ожидалось 0, получили %d", result)
	}

	if result := maxChunks([]int{42}); result != 42 {
		t.Errorf("Ожидалось 42, получили %d", result)
	}
}
