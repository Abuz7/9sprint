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
	// ваш код здесь
	if size <= 0 {
		return nil
	}
	a := rand.NewSource(time.Now().UnixNano())
	rand := rand.New(a)

	Slice := make([]int, size)
	for i := 0; i < size; i++ {
		Slice[i] = rand.Intn(size + 1)
	}

	return Slice
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	// ваш код здесь
	if len(data) == 0 {
		return 0
	}
	MaxSlice := data[0]
	for _, t := range data[1:] {
		if t > MaxSlice {
			MaxSlice = t
		}
	}

	return MaxSlice
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	// ваш код здесь
	if len(data) == 0 {
		return 0
	}

	if len(data) < CHUNKS {
		return maximum(data)
	}

	var wg sync.WaitGroup
	MaxNumber := make([]int, CHUNKS)

	Chunk := len(data) / CHUNKS

	for i := 0; i < CHUNKS; i++ {

		wg.Add(1)
		go func(i int) {
			defer wg.Done()

			Start := i * Chunk
			End := Start + Chunk

			if i == CHUNKS-1 {
				End = len(data)
			}

			MaxNumber[i] = maximum(data[Start:End])
		}(i)
	}

	wg.Wait()
	return maximum(MaxNumber)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел", SIZE)
	// ваш код здесь
	Slice := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	// ваш код здесь
	startSimpleMax := time.Now()
	Max := maximum(Slice)
	elapsedSimpleMax := time.Since(startSimpleMax) / 1000 //микросекунды

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", Max, elapsedSimpleMax)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	// ваш код здесь
	startMaxChunks := time.Now()
	Max = maxChunks(Slice)
	elapsedMaxChunks := time.Since(startMaxChunks) / 1000 //микросекунды

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", Max, elapsedMaxChunks)
}
