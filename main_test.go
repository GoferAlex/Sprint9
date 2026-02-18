package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateRandomElementsWhenSizeSliceLessThenZero(t *testing.T) {
	n := generateRandomElements(0)
	assert.Nil(t, n)

	n = generateRandomElements(-1)
	require.Nil(t, n)
}

func TestMaximumEmptySlice(t *testing.T) {
	var s1 []int
	i := maximum(s1)
	assert.Equal(t, 0, i)

	s2 := []int{}
	i = maximum(s2)
	require.Equal(t, 0, i)
}

func TestMaxChunksEmptySlice(t *testing.T) {
	var s1 []int
	i := maxChunks(s1)
	assert.Equal(t, 0, i)

	s2 := []int{}
	i = maxChunks(s2)
	require.Equal(t, 0, i)
}
