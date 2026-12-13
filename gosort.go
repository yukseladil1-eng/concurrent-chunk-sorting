// Adil Yuksel241ADB145
// Resources used: <every AI tool, website and book you used; details in comments where you used them>

package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "Adil"
	StudentSurname = "Yuksel"
	StudentID      = "241ADB145"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
func ChunkCount(n int) int {
	parca := 4
	for parca*parca < n {
		parca++
	}
	return parca
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
func SplitChunks(nums []int, k int) [][]int {
	sonuc := make([][]int, k)
	uzunluk := len(nums) / k
	kalan := len(nums) % k
	baslangic := 0
	for sira := 0; sira < k; sira++ {
		boyut := uzunluk
		if sira < kalan {
			boyut++
		}
		bitis := baslangic + boyut
		sonuc[sira] = nums[baslangic:bitis]
		baslangic = bitis
	}
	return sonuc
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
func MergeTwo(a, b []int) []int {
	sonuc := make([]int, 0, len(a)+len(b))
	birinci, ikinci := 0, 0
	for birinci < len(a) && ikinci < len(b) {
		if a[birinci] <= b[ikinci] {
			sonuc = append(sonuc, a[birinci])
			birinci++
		} else {
			sonuc = append(sonuc, b[ikinci])
			ikinci++
		}
	}
	sonuc = append(sonuc, a[birinci:]...)
	sonuc = append(sonuc, b[ikinci:]...)
	return sonuc
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return nil
	}
	parcalar := chunks
	for len(parcalar) > 1 {
		yeni := make([][]int, 0, (len(parcalar)+1)/2)
		for sira := 0; sira < len(parcalar); sira += 2 {
			if sira+1 < len(parcalar) {
				yeni = append(yeni, MergeTwo(parcalar[sira], parcalar[sira+1]))
			} else {
				yeni = append(yeni, parcalar[sira])
			}
		}
		parcalar = yeni
	}
	return MergeTwo(parcalar[0], nil)
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var bekleme sync.WaitGroup
	for _, parca := range chunks {
		bekleme.Add(1)
		go func(sayilar []int) {
			defer bekleme.Done()
			sortFn(sayilar)
		}(parca)
	}
	bekleme.Wait()
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	kopya := make([]int, len(nums))
	copy(kopya, nums)
	parca := ChunkCount(len(kopya))
	parcalar := SplitChunks(kopya, parca)
	SortChunks(parcalar, SortChunk)
	return MergeAll(parcalar)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
func ParseNumbers(text string) ([]int, error) {
	var sonuc []int
	for sira, satir := range strings.Split(text, "\n") {
		satir = strings.TrimSpace(satir)
		if satir == "" {
			continue
		}
		sayi, hata := strconv.Atoi(satir)
		if hata != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q: %w", sira+1, satir, hata)
		}
		sonuc = append(sonuc, sayi)
	}
	return sonuc, nil
}
