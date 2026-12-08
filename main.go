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
	if size <= 0 {
		panic("ошибка,число некорретное")
	}
	randSlice := make([]int, size)
	if len(randSlice) == 0 {
		return nil
	}

	src := rand.NewSource(time.Now().UnixNano())
	r := rand.New(src)
	for i := range randSlice {
		randSlice[i] = r.Int()
	}
	return randSlice
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	// ваш код здесь
	if len(data) == 0 {
		return 0
	}
	maxN := data[0]
	for _, n := range data[1:] {
		if n > maxN {
			maxN = n
		}
	}
	return maxN
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	lenSlice := len(data)
	сhunkSize := (lenSlice + CHUNKS - 1) / CHUNKS
	var maxSlice []int
	for i := 1; i <= CHUNKS; i++ {
		wg.Add(1)
		go func(data []int, i, chunk int) {
			defer wg.Done()
			start := chunk * (i - 1)
			end := chunk * i
			if end > len(data) {
				end = len(data)
			}
			if start >= end {
				return
			}
			localmax := data[start]
			for _, n := range data[start:end] {
				if n > localmax {
					localmax = n
				}
			}
			mu.Lock()
			maxSlice = append(maxSlice, localmax)
			mu.Unlock()
		}(data, i, сhunkSize)
	}
	wg.Wait()
	if len(maxSlice) == 0 {
		return 0
	}
	maxN := maxSlice[0]
	for _, n := range maxSlice {
		if n > maxN {
			maxN = n
		}
	}
	return maxN
}

func main() {
	fmt.Printf("Генерируем %d целых чисел", SIZE)
	randElement := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	maximum(randElement)
	start := time.Now()
	max := maximum(randElement)
	ms := time.Since(start)
	elapsed := ms.Milliseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
	fmt.Printf("Ищем максимальное значение в %d потоков", CHUNKS)
	start = time.Now()
	maxChunks(randElement)
	ms = time.Since(start)
	elapsed = ms.Milliseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
