package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8

	randomUpperBound = 1_000_000
)

// generateRandomElements возвращает size положительных случайных чисел.
// Для нулевого или отрицательного размера возвращается пустой слайс.
func generateRandomElements(size int) []int {
	if size <= 0 {
		return nil
	}

	data := make([]int, size)
	for index := range data {
		data[index] = rand.Intn(randomUpperBound) + 1
	}
	return data
}

// maximum находит максимум; для пустого слайса возвращает 0.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}

	maxValue := data[0]
	for _, value := range data[1:] {
		if value > maxValue {
			maxValue = value
		}
	}
	return maxValue
}

// maxChunks находит максимум в восьми горутинах, не изменяя исходный слайс.
// Для пустого слайса возвращает 0.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}

	chunkMaxima := make([]int, CHUNKS)
	chunkSize := len(data) / CHUNKS
	var workers sync.WaitGroup

	for chunkIndex := 0; chunkIndex < CHUNKS; chunkIndex++ {
		start := chunkIndex * chunkSize
		end := start + chunkSize
		if chunkIndex == CHUNKS-1 {
			// Последняя часть включает остаток от деления длины на CHUNKS.
			end = len(data)
		}

		workers.Add(1)
		go func(index int, chunk []int) {
			defer workers.Done()

			// При len(data) < CHUNKS часть срезов пустая. Используем
			// существующий элемент, чтобы ноль не исказил отрицательный максимум.
			chunkMaxima[index] = data[0]
			if len(chunk) > 0 {
				chunkMaxima[index] = maximum(chunk)
			}
		}(chunkIndex, data[start:end])
	}

	workers.Wait()
	return maximum(chunkMaxima)
}

func main() {
	fmt.Printf("Генерируем %d целых положительных чисел\n", SIZE)
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение последовательно")
	startedAt := time.Now()
	maxValue := maximum(data)
	elapsed := time.Since(startedAt).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n", maxValue, elapsed)

	fmt.Printf("Ищем максимальное значение в %d горутинах\n", CHUNKS)
	startedAt = time.Now()
	maxValue = maxChunks(data)
	elapsed = time.Since(startedAt).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n", maxValue, elapsed)
}
