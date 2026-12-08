package main

import (
	"fmt"
	"testing"
)

// Пишите тесты в этом файле

func TestGenerateRandomElements(t *testing.T) {
	sizes := []int{1, 1000000}
	for _, size := range sizes {
		result := generateRandomElements(size)

		if size == 0 {
			if result != nil {
				t.Fatalf("ожидался nil при size=%d", size)
			}
			continue
		}

		if result == nil || len(result) != size {
			t.Fatalf("неверный результат при size=%d", size)
		}
	}
}
func TestGenerateRandomElementsInvalidSize(t *testing.T) {
	sizes := []int{0, -1}

	for _, size := range sizes {
		t.Run(fmt.Sprintf("size_%d", size), func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatalf("ожидалась паника при size=%d", size)
				}
			}()

			generateRandomElements(size)
		})
	}
}
func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{
			name: "empty slice",
			data: []int{},
			want: 0,
		},
		{
			name: "positive numbers",
			data: []int{1, 5, 3},
			want: 5,
		},
		{
			name: "negative numbers",
			data: []int{-5, -2, -10},
			want: -2,
		},
	}
	for _, tt := range tests {
		result := maximum(tt.data)
		if result != tt.want {
			t.Errorf("%s: ожидалось %d, получено %d",
				tt.name, tt.want, result)
		}
	}
}
