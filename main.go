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
		return nil
	}

	var slice []int

	generator := rand.NewSource(time.Now().Unix())
	for i := 0; i < size; i++ {
		// получаем случайное число
		randomNumber := generator.Int63()
		slice = append(slice, int(randomNumber))
	}
	return slice
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	var max int

	if len(data) == 0 {
		return 0
	}

	for _, v := range data {
		if v > max {
			max = v
		}
	}
	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}

	var (
		max int
		wg  sync.WaitGroup
	)

	newSlice := make([]int, CHUNKS)

	for i := 0; i < 8; i++ {
		wg.Add(1)
		// вычисляем размер среза
		sizeCut := len(data) / CHUNKS
		// вычисляем начальный индекс среза
		startIndexCut := i * sizeCut
		// вычисляем конечный индекс среза
		finishIndexCut := startIndexCut + sizeCut
		// инициализируем срез
		cut := data[startIndexCut:finishIndexCut]
		go func(s []int) {
			defer wg.Done()
			for _, v := range s {
				if v > newSlice[i] {
					newSlice[i] = v
				}
			}
		}(cut)
	}
	wg.Wait()
	for i, v := range newSlice {
		if newSlice[i] > max {
			max = v
		}
	}
	return max
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	slice := generateRandomElements(SIZE) // ваш код здесь

	fmt.Println("Ищем максимальное значение в один поток")

	var (
		t       time.Time
		elapsed time.Duration
	)

	t = time.Now()

	max := maximum(slice) // ваш код здесь

	elapsed = time.Since(t) / time.Microsecond

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)

	t = time.Now()

	max = maxChunks(slice) // ваш код здесь

	elapsed = time.Since(t) / time.Microsecond

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
