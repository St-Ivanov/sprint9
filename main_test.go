package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCreateSlice(t *testing.T) {
	slice := generateRandomElements(SIZE)

	require.Len(t, slice, SIZE)
}

func TestMaximum(t *testing.T) {
	// len 0.
	slice := generateRandomElements(0)
	result := maximum(slice)
	require.Equal(t, result, 0)

	// len 1.
	slice = generateRandomElements(1)
	result = maximum(slice)
	require.Equal(t, result, slice[0])

	// len SIZE.
	slice = generateRandomElements(SIZE)
	slice[SIZE-1] = RANGE
	result = maximum(slice)
	require.Equal(t, result, RANGE)
}
