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
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	if size < 1 {
		return nil
	}

	src := rand.NewSource(time.Now().UnixNano())
	rnd := rand.New(src)

	result := make([]int, size)

	for i := 0; i < size; i++ {
		result[i] = rnd.Int()
	}

	return result
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	length := len(data)
	if length == 0 {
		return 0
	}

	var max = data[0]

	for _, value := range data {
		if value > max {
			max = value
		}
	}

	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}

	chunkLen := len(data) / CHUNKS
	result := make([]int, CHUNKS)
	wg := sync.WaitGroup{}

	for i := 0; i < CHUNKS; i++ {
		wg.Add(1)

		start := i * chunkLen
		end := start + chunkLen

		if i == CHUNKS-1 {
			end = len(data)
		}
		go func(data []int, idx int) {
			defer wg.Done()

			result[idx] = maximum(data)
		}(data[start:end], i)
	}

	wg.Wait()
	return maximum(result)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n\n", SIZE)
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	now := time.Now()
	max := maximum(data)
	elapsed := time.Since(now).Abs().Milliseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	now = time.Now()
	max = maxChunks(data)
	elapsed = time.Since(now).Abs().Milliseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
