package main

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Тесты для функций генерации и обработки данных

func TestGenerateRandomNumbers(t *testing.T) {
	result := generateRandomElements(0)
	require.Nil(t, result, "Expected nil for zero size")

	result = generateRandomElements(-1)
	require.Nil(t, result, "Expected nil for negative size")

	testCases := []int{1, 100, 1111, 33333, 555555, 77777777}
	for _, size := range testCases {
		result := generateRandomElements(size)
		assert.Len(t, result, size, "Expected length does not match")
	}
}

func TestFindMaximum(t *testing.T) {
	testCases := []struct {
		name     string
		input    []int
		expected int
	}{
		{
			name:     "empty slice",
			input:    []int{},
			expected: 0,
		},
		{
			name:     "single element",
			input:    []int{42},
			expected: 42,
		},
		{
			name:     "all positive numbers",
			input:    []int{1, 5, 3, 9, 2},
			expected: 9,
		},
		{
			name:     "all negative numbers",
			input:    []int{-5, -1, -10, -3},
			expected: -1,
		},
		{
			name:     "mixed values",
			input:    []int{-5, 10, -3, 25, 0},
			expected: 25,
		},
		{
			name:     "including zero",
			input:    []int{-10, -5, 0, -3},
			expected: 0,
		},
		{
			name:     "duplicate max values",
			input:    []int{5, 10, 10, 3, 10},
			expected: 10,
		},
		{
			name:     "large integers",
			input:    []int{math.MaxInt32, math.MinInt32, 0},
			expected: math.MaxInt32,
		},
		{
			name:     "max at start",
			input:    []int{100, 99, 98, 97},
			expected: 100,
		},
		{
			name:     "max at end",
			input:    []int{1, 2, 3, 4, 5},
			expected: 5,
		},
		{
			name:     "max in middle",
			input:    []int{1, 2, 10, 3, 4},
			expected: 10,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := maximum(tc.input)
			if result != tc.expected {
				t.Errorf("maximum(%v) = %d, expected %d", tc.input, result, tc.expected)
			}
		})
	}
}

// Проверка, что функция не изменяет исходный слайс
func TestFindMaximum_OriginalSliceUnchanged(t *testing.T) {
	original := []int{3, 1, 4, 1, 5, 9, 2}
	expected := []int{3, 1, 4, 1, 5, 9, 2} // Копия для сравнения

	result := maximum(original)

	if result != 9 {
		t.Errorf("Expected 9, got %d", result)
	}

	// Проверяем, что исходный слайс не изменился
	if len(original) != len(expected) {
		t.Errorf("Original slice length changed")
	}

	for i := range original {
		if original[i] != expected[i] {
			t.Errorf("Original slice modified at index %d", i)
		}
	}
}

func TestFindMaximum_EdgeCases(t *testing.T) {
	t.Run("nil slice", func(t *testing.T) {
		result := maximum(nil)
		if result != 0 {
			t.Errorf("maximum(nil) = %d, expected 0", result)
		}
	})

	t.Run("large slice performance", func(t *testing.T) {
		largeSlice := make([]int, 1_000_000)
		for i := range largeSlice {
			largeSlice[i] = i
		}
		largeSlice[500_000] = 9_999_999 // Устанавливаем максимальное значение в середину

		result := maximum(largeSlice)
		if result != 9_999_999 {
			t.Errorf("maximum(largeSlice) = %d, expected 9_999_999", result)
		}
	})

	t.Run("all identical values", func(t *testing.T) {
		data := []int{7, 7, 7, 7, 7}
		result := maximum(data)
		if result != 7 {
			t.Errorf("maximum(%v) = %d, expected 7", data, result)
		}
	})
}

func TestMaxChunks(t *testing.T) {
	testCases := []struct {
		name     string
		input    []int
		expected int
	}{
		{
			name:     "empty slice",
			input:    []int{},
			expected: 0,
		},
		{
			name:     "single element",
			input:    []int{42},
			expected: 42,
		},
		{
			name:     "fewer elements than CHUNKS",
			input:    []int{1, 2, 3, 4}, // 4 элемента при CHUNKS=8
			expected: 4,
		},
		{
			name:     "exactly CHUNKS elements",
			input:    make([]int, CHUNKS),
			expected: 0,
		},
		{
			name:     "large slice with known maximum",
			input:    []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16},
			expected: 16,
		},
		{
			name:     "maximum in first chunk",
			input:    []int{100, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15},
			expected: 100,
		},
		{
			name:     "maximum in last chunk",
			input:    []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 100},
			expected: 100,
		},
		{
			name:     "maximum in middle chunk",
			input:    []int{1, 2, 3, 4, 100, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15},
			expected: 100,
		},
		{
			name:     "all identical values",
			input:    make([]int, 100),
			expected: 0,
		},
		{
			name:     "negative values",
			input:    []int{-10, -5, -20, -1, -15, -3, -7, -2},
			expected: -1,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := maxChunks(tc.input)
			if result != tc.expected {
				t.Errorf("maxChunks(%v) = %d, expected %d", tc.input, result, tc.expected)
			}
		})
	}
}

func TestMaxChunks_EdgeCases(t *testing.T) {
	t.Run("nil slice", func(t *testing.T) {
		result := maxChunks(nil)
		if result != 0 {
			t.Errorf("maxChunks(nil) = %d, expected 0", result)
		}
	})

	t.Run("very large slice", func(t *testing.T) {
		largeSlice := make([]int, 1_000_000)
		for i := range largeSlice {
			largeSlice[i] = i
		}
		largeSlice[250_000] = 9_999_999  // Максимум в первом чанке
		largeSlice[750_000] = 8_888_888  // Максимум в среднем чанке
		largeSlice[999_999] = 10_000_000 // Максимум в последнем чанке

		result := maxChunks(largeSlice)
		expected := 10_000_000
		if result != expected {
			t.Errorf("maxChunks(largeSlice) = %d, expected %d", result, expected)
		}
	})

	t.Run("not divisible by CHUNKS", func(t *testing.T) {
		data := make([]int, 100) // 100 / 8 = 12.5 → не делится нацело
		for i := range data {
			data[i] = i
		}
		data[99] = 999 // Максимум в последнем чанке

		result := maxChunks(data)
		if result != 999 {
			t.Errorf("maxChunks(notDivisible) = %d, expected 999", result)
		}
	})
}

func TestMaxChunks_ConcurrencySafety(t *testing.T) {
	t.Run("concurrent access test", func(t *testing.T) {
		// Тест на отсутствие гонок данных
		data := make([]int, 1000)
		for i := range data {
			data[i] = i
		}

		// Запускаем многократно для выявления race conditions
		for i := 0; i < 100; i++ {
			result := maxChunks(data)
			if result != 999 {
				t.Errorf("Iteration %d: maxChunks() = %d, expected 999", i, result)
			}
		}
	})
}
