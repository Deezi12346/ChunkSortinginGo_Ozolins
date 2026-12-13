// Kristians Ozolins 251RDC075
// Resources used: ChatGPT (https://chatgpt.com/share/6b1f0055-5ab8-83eb-988f-e80c3ffa841d), AI assistants, prompts in comments below), Tour of Go (go.dev/tour), assignment text (WaitGroup example)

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
func ChunkCount(n int) int {
	// AI (ChatGPT): prompt "need ChunkCount(n int) int in go, should give ceil(sqrt(n))
	//   but never less than 4 ... whats a simple way without math.Sqrt"
	//   I used the idea of a loop with k*k instead of math.Sqrt to avoid float rounding.
	k := 0
	for k*k < n {
		k++
	}
	if k < 4 {
		k = 4
	}
	return k
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
func SplitChunks(nums []int, k int) [][]int {
	// AI (ChatGPT): prompt "how do i split a slice into exactly k chunks in go ...
	//   sizes differ max by 1 and bigger ones first ... how do i figure out the sizes"
	//   I used the len/k and len%k idea for the sizes; I cut the chunks off the front
	//   of nums instead of keeping start and end.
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
	// AI (ChatGPT): prompt "how would u merge two sorted slices into a new sorted one
	//   in go using two indexes, always taking the smaller front element"
	//   I used the two-index idea; I add the leftovers with append(...) instead of extra loops.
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
	// AI (ChatGPT): prompt "now i need MergeAll ... is merging one by one ok or should
	//   i merge in pairs, and why is one faster"
	//   I used merging in pairs, one by one was too slow for big inputs.
	if len(chunks) == 0 {
		return nil
	}
	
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
	// Assignment text, section 6: sync.WaitGroup example.
	// AI (ChatGPT): prompt "need SortChunks how do i do it with sync WaitGroup? also why
	//   does wg Add need to be before the go statement and why use defer wg Done"
	//   I used the WaitGroup pattern; I loop with range instead of an index.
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
	// AI (ChatGPT): prompt "how do i put them together in ConcurrentSort so the original
	//   input slice doesnt change? why would sorting the sub slices change the original"
	//   I used the idea to copy nums with make and copy before splitting.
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
	// AI (ChatGPT): prompt "need ParseNumbers ... one integer per line ... on the first bad
	//   line return an error that says line N ... with strings Split, TrimSpace, strconv Atoi
	//   and fmt Errorf"
	//   I used Split, TrimSpace, Atoi and Errorf like suggested; I use %q so the bad text
	//   is shown in quotes.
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
