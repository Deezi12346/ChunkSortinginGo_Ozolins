// Kristians Ozolins 251RDC075

package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)
// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "Kristians"
	StudentSurname = "Ozolins"
	StudentID      = "251RDC075"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns ceil(sqrt(n)), but never fewer than 4. (grade 4)
// Written with help from Claude: integer loop instead of math.Sqrt.
func ChunkCount(n int) int {
	k := 0
	for k*k < n {
		k = k + 1
	}
	if k < 4 {
		k = 4
	}
	return k
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
func SplitChunks(nums []int, k int) [][]int {

	size := len(nums) / k  // how many numbers each chunk gets
	extra := len(nums) % k // leftover numbers, the first chunks take one each
	var chunks [][]int
	for i := 0; i < k; i = i + 1 {
		n := size
		if i < extra {
			n = n + 1
		}
		chunks = append(chunks, nums[:n]) // cut off the next chunk
		nums = nums[n:]                   // keep going with what is left
	}
	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
func MergeTwo(a, b []int) []int {
	result := make([]int, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] { // take the smaller one from the front
			result = append(result, a[i])
			i = i + 1
		} else {
			result = append(result, b[j])
			j = j + 1
		}
	}
	// one slice is done, so just add whatever is left in the other one
	result = append(result, a[i:]...)
	result = append(result, b[j:]...)
	return result
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return nil
	}
	// merge chunks two at a time and keep repeating until only one is left
	// (one by one was too slow for big inputs)
	for len(chunks) > 1 {
		var next [][]int
		for i := 0; i < len(chunks); i = i + 2 {
			if i+1 < len(chunks) {
				next = append(next, MergeTwo(chunks[i], chunks[i+1]))
			} else {
				next = append(next, chunks[i]) // no pair for this one, it waits for the next round
			}
		}
		chunks = next
	}
	return chunks[0]
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup
	for _, c := range chunks {
		wg.Add(1) // one more goroutine to wait for, has to be before go
		go func(chunk []int) {
			defer wg.Done() // tell the WaitGroup this one is finished
			sortFn(chunk)
		}(c)
	}
	wg.Wait() // wait here until every chunk is sorted
}


// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	// make a copy first, because the chunks share memory with the slice
	// and sorting them would also change nums
	numsCopy := make([]int, len(nums))
	copy(numsCopy, nums)

	k := ChunkCount(len(numsCopy))
	chunks := SplitChunks(numsCopy, k)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}


// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
func ParseNumbers(text string) ([]int, error) {
	var nums []int
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		line = strings.TrimSpace(line) // gets rid of spaces, tabs and \r
		if line == "" {
			continue // blank line, just skip it
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			// i starts from 0, but line numbers start from 1
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}
		nums = append(nums, n)
	}
	return nums, nil
}
