package main

import (
	"fmt"
	"reflect"
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	minInt := -int(^uint(0)>>1) - 1
	for _, size := range []int{minInt, -1, 0, 1, 7, 8, 9, 10_000} {
		t.Run(fmt.Sprintf("size=%d", size), func(t *testing.T) {
			data := generateRandomElements(size)
			wantLength := size
			if wantLength < 0 {
				wantLength = 0
			}
			if len(data) != wantLength {
				t.Fatalf("длина = %d, ожидалось %d", len(data), wantLength)
			}
			for index, value := range data {
				if value <= 0 {
					t.Fatalf("data[%d] = %d: число должно быть положительным", index, value)
				}
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	minInt := -maxInt - 1
	tests := []struct {
		name string
		data []int
		want int
	}{
		{name: "nil", data: nil, want: 0},
		{name: "пустой слайс", data: []int{}, want: 0},
		{name: "один элемент", data: []int{42}, want: 42},
		{name: "один ноль", data: []int{0}, want: 0},
		{name: "один отрицательный", data: []int{-42}, want: -42},
		{name: "максимум в начале", data: []int{9, 2, 1}, want: 9},
		{name: "максимум в середине", data: []int{2, 9, 1}, want: 9},
		{name: "максимум в конце", data: []int{1, 2, 9}, want: 9},
		{name: "одинаковые элементы", data: []int{7, 7, 7}, want: 7},
		{name: "отрицательные элементы", data: []int{-8, -2, -5}, want: -2},
		{name: "смешанные элементы", data: []int{-8, 0, 5, -2}, want: 5},
		{name: "минимальный int", data: []int{minInt}, want: minInt},
		{name: "границы int", data: []int{minInt, 0, maxInt}, want: maxInt},
		{name: "восемь элементов", data: []int{1, 2, 3, 4, 5, 6, 7, 8}, want: 8},
		{name: "максимум в остатке", data: []int{1, 2, 3, 4, 5, 6, 7, 8, 99}, want: 99},
	}

	for _, search := range []struct {
		name string
		find func([]int) int
	}{
		{name: "maximum", find: maximum},
		{name: "maxChunks", find: maxChunks},
	} {
		t.Run(search.name, func(t *testing.T) {
			for _, tt := range tests {
				t.Run(tt.name, func(t *testing.T) {
					if got := search.find(tt.data); got != tt.want {
						t.Errorf("получено %d, ожидалось %d", got, tt.want)
					}
				})
			}
		})
	}
}

// Помещаем единственный максимум в каждую возможную позицию, включая
// границы частей и остаток. Это обнаруживает пропущенные элементы.
func TestMaxChunksCoversEveryElement(t *testing.T) {
	for size := 1; size <= 2*CHUNKS+3; size++ {
		for maxIndex := 0; maxIndex < size; maxIndex++ {
			data := make([]int, size)
			for index := range data {
				data[index] = -100
			}
			data[maxIndex] = -1
			if got := maxChunks(data); got != -1 {
				t.Fatalf("длина %d, максимум на позиции %d: получено %d, ожидалось -1", size, maxIndex, got)
			}
		}
	}
}

func TestSearchPreservesInput(t *testing.T) {
	data := []int{3, -4, 99, 2, 1, 8, 6, 0, 17}
	original := append([]int(nil), data...)
	maximum(data)
	maxChunks(data)
	if !reflect.DeepEqual(data, original) {
		t.Fatalf("исходный слайс изменился: %v", data)
	}
}

// Генерация данных не включается в измеряемое время.
var benchmarkResult int

func BenchmarkMaximum(b *testing.B) {
	data := generateRandomElements(10_000_000)
	b.ReportAllocs()
	b.ResetTimer()
	for iteration := 0; iteration < b.N; iteration++ {
		benchmarkResult = maximum(data)
	}
}

func BenchmarkMaxChunks(b *testing.B) {
	data := generateRandomElements(10_000_000)
	b.ReportAllocs()
	b.ResetTimer()
	for iteration := 0; iteration < b.N; iteration++ {
		benchmarkResult = maxChunks(data)
	}
}
