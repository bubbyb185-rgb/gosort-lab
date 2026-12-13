package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// CHUNK_SIZE is the fixed number of elements sorted by each goroutine.
const CHUNK_SIZE = 100

func main() {
	nums := readInts()
	sorted := concurrentSort(nums)
	out := bufio.NewWriter(os.Stdout)
	for _, n := range sorted {
		fmt.Fprintln(out, n)
	}
	out.Flush()
}

// readInts reads integers from standard input, one per line, until end of
// input. Empty lines are ignored.
func readInts() []int {
	var nums []int
	scanner := bufio.NewScanner(os.Stdin)
	// Allow long lines just in case.
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			continue
		}
		nums = append(nums, n)
	}
	return nums
}

// concurrentSort splits nums into chunks of CHUNK_SIZE elements, sorts each
// chunk in its own goroutine, and merges the sorted chunks into one sorted
// slice. Each goroutine writes only to its own pre-allocated slot of the
// results slice, so no mutex is needed and there are no data races.
func concurrentSort(nums []int) []int {
	if len(nums) == 0 {
		return nums
	}

	// Split the input into chunks (the last chunk may be smaller).
	numChunks := (len(nums) + CHUNK_SIZE - 1) / CHUNK_SIZE
	results := make([][]int, numChunks)

	var wg sync.WaitGroup
	for i := 0; i < numChunks; i++ {
		start := i * CHUNK_SIZE
		end := start + CHUNK_SIZE
		if end > len(nums) {
			end = len(nums)
		}
		// Copy the chunk so each goroutine sorts its own data.
		chunk := make([]int, end-start)
		copy(chunk, nums[start:end])

		wg.Add(1)
		go func(idx int, data []int) {
			defer wg.Done()
			sort.Ints(data)
			results[idx] = data // each goroutine writes only to its own slot
		}(i, chunk)
	}
	wg.Wait()

	// Merge the sorted chunks in the main goroutine.
	return mergeChunks(results)
}

// mergeChunks merges several sorted slices into one sorted slice by
// repeatedly merging pairs of slices.
func mergeChunks(chunks [][]int) []int {
	if len(chunks) == 0 {
		return nil
	}
	for len(chunks) > 1 {
		var merged [][]int
		for i := 0; i < len(chunks); i += 2 {
			if i+1 < len(chunks) {
				merged = append(merged, mergeTwo(chunks[i], chunks[i+1]))
			} else {
				merged = append(merged, chunks[i])
			}
		}
		chunks = merged
	}
	return chunks[0]
}

// mergeTwo merges two sorted slices into one sorted slice.
func mergeTwo(a, b []int) []int {
	result := make([]int, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}
	result = append(result, a[i:]...)
	result = append(result, b[j:]...)
	return result
}
