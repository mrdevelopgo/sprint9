package main

import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
		want int
	}{
		{"zero size", 0, 0},
		{"positive size", 100, 100},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateRandomElements(tt.size)
			if len(got) != tt.want {
				t.Errorf("generateRandomElements() length = %v, want %v", len(got), tt.want)
			}
			for _, v := range got {
				if v < 0 {
					t.Errorf("generateRandomElements() produced negative value %v", v)
				}
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"empty slice", []int{}, 0},
		{"single element", []int{42}, 42},
		{"multiple elements", []int{1, 5, 3, 9, 2}, 9},
		{"all equal", []int{7, 7, 7}, 7},
		{"negative numbers", []int{-10, -20, -5}, -5}, // but task says positive, still works
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maximum(tt.data); got != tt.want {
				t.Errorf("maximum() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"empty slice", []int{}, 0},
		{"single element", []int{100}, 100},
		{"small slice less than CHUNKS", []int{3, 1, 4, 1, 5, 9}, 9},
		{"large slice", generateRandomElements(10000), 0}, // will compare later
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maxChunks(tt.data)
			if tt.name == "large slice" {
				want := maximum(tt.data)
				if got != want {
					t.Errorf("maxChunks() = %v, want %v", got, want)
				}
			} else {
				if got != tt.want {
					t.Errorf("maxChunks() = %v, want %v", got, tt.want)
				}
			}
		})
	}
}
