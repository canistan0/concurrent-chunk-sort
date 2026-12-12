// YabeshCanistan Rajkumar 231ADB199
// Resources used: <Donovan and Kernighan, The Go Programming Language (2015), chapters 4, 8 and 9; https://go.dev/tour/; https://pkg.go.dev/sync#WaitGroup>

package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "YabeshCanistan"
	StudentSurname = "Rajkumar"
	StudentID      = "231ADB199"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
func ChunkCount(n int) int {
	// The assignment requires at least four chunks.
	if n <= 16 {
		return 4
	}

	return int(math.Ceil(math.Sqrt(float64(n))))
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)

func SplitChunks(nums []int, k int) [][]int {
	chunks := make([][]int, k)
	baseSize := len(nums) / k
	extra := len(nums) % k
	start := 0

	for i := 0; i < k; i++ {
		size := baseSize

		// Put the extra numbers in the first chunks.
		if i < extra {
			size++
		}

		chunks[i] = nums[start : start+size]
		start += size
	}

	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)

func MergeTwo(a, b []int) []int {
	result := make([]int, 0, len(a)+len(b))
	i := 0
	j := 0

	// Add the smaller number from the two slices.
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}

	// Add any numbers that are left.
	result = append(result, a[i:]...)
	result = append(result, b[j:]...)

	return result
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)

func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return []int{}
	}

	// Copy the list of chunks.
	current := make([][]int, len(chunks))
	copy(current, chunks)

	// Merge pairs until only one sorted slice remains.
	for len(current) > 1 {
		next := make([][]int, 0, (len(current)+1)/2)

		for i := 0; i < len(current); i += 2 {
			if i+1 < len(current) {
				merged := MergeTwo(current[i], current[i+1])
				next = append(next, merged)
			} else {
				// Keep the last chunk if it has no partner.
				next = append(next, current[i])
			}
		}

		current = next
	}

	return current[0]
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)

func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup

	for _, chunk := range chunks {
		wg.Add(1)

		go func(part []int) {
			defer wg.Done()
			sortFn(part)
		}(chunk)
	}

	// Wait until all chunks are sorted.
	wg.Wait()
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)

func ConcurrentSort(nums []int) []int {
	// Copy the numbers so the original slice does not change.
	numbers := make([]int, len(nums))
	copy(numbers, nums)

	k := ChunkCount(len(numbers))
	chunks := SplitChunks(numbers, k)
	SortChunks(chunks, SortChunk)

	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)

func ParseNumbers(text string) ([]int, error) {
	numbers := make([]int, 0)
	lines := strings.Split(text, "\n")

	for i, line := range lines {
		// Remove spaces, tabs and carriage returns.
		line = strings.TrimSpace(line)

		// Ignore empty lines.
		if line == "" {
			continue
		}

		number, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf(
				"line %d: invalid integer %q", i+1, line,
			)
		}

		numbers = append(numbers, number)
	}

	return numbers, nil
}
