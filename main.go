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
	RANGE  = 1_000_000_000
)

var (
	wg sync.WaitGroup
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	slice := make([]int, size)
	for i := 0; i < size; i++ {
		slice[i] = rand.Int() % RANGE
	}
	return slice
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	// ваш код здесь
	if len(data) == 0 {
		return 0
	}
	// find maximum.
	mx := data[0]
	for i := 1; i < len(data); i++ {
		if data[i] > mx {
			mx = data[i]
		}
	}

	return mx
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	if CHUNKS == 0 {
		return 0
	}

	result := make([]int, CHUNKS)
	wg.Add(CHUNKS)
	var ratio int = SIZE / CHUNKS

	for i := 0; i < CHUNKS; i++ {
		var right int
		left := i * ratio
		if i+1 == CHUNKS {
			right = len(data)
		} else {
			right = (i + 1) * ratio
		}
		slice := data[left:right]
		go func() {
			result[i] = maximum(slice)
			wg.Done()
		}()
	}
	wg.Wait()
	return maximum(result)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел", SIZE)
	// ваш код здесь
	data := generateRandomElements(SIZE)

	fmt.Println("\nИщем максимальное значение в один поток")
	// ваш код здесь
	start := time.Now()
	max := maximum(data)
	elapsed := time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков", CHUNKS)
	// ваш код здесь
	start = time.Now()
	max = maxChunks(data)
	elapsed = time.Since(start).Microseconds()

	fmt.Printf("\nМаксимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
