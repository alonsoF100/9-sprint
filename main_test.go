package main

import (
	"testing"

	"github.com/go-playground/assert/v2"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
		want bool
	}{
		{
			name: "positive size",
			size: 10,
			want: true,
		},
		{
			name: "negative size",
			size: -10,
			want: false,
		},
		{
			name: "zero size",
			size: 0,
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := generateRandomElements(tt.size)
			if tt.want {
				assert.Equal(t, tt.size, len(data))
			} else {
				assert.Equal(t, nil, data)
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
		{
			name: "empty slie",
			data: []int{},
			want: 0,
		},
		{
			name: "slie with single element",
			data: []int{1},
			want: 1,
		},
		{
			name: "normal slice",
			data: []int{1, 2, 3, 4, 5},
			want: 5,
		},
		{
			name: "normal slie with negatives",
			data: []int{-1, -12, -13},
			want: -1,
		},
		{
			name: "slice with same elements",
			data: []int{1, 1, 1, 1, 1, 1},
			want: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			max := maximum(tt.data)
			assert.Equal(t, tt.want, max)
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{
			name: "empty slie",
			data: []int{},
			want: 0,
		},
		{
			name: "slie with single element",
			data: []int{1},
			want: 1,
		},
		{
			name: "normal slice",
			data: []int{1, 2, 3, 4, 5},
			want: 5,
		},
		{
			name: "normal slie with negatives",
			data: []int{-1, -12, -13},
			want: -1,
		},
		{
			name: "slice with same elements",
			data: []int{1, 1, 1, 1, 1, 1},
			want: 1,
		},
		{
			name: "slice with elements < chunks",
			data: []int{1, 1, 1},
			want: 1,
		},
		{
			name: "slice with elements > chunks",
			data: []int{1, 1, 1, 1, 1, 1, 77, 2, 2, 2, 2, 2, 2},
			want: 77,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			max := maximum(tt.data)
			assert.Equal(t, tt.want, max)
		})
	}
}
