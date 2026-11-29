package datastructure

import (
	"fmt"
	"math/rand"
	"reflect"
	"sort"
	"strings"
	"testing"
)

func experimentWords(n int) []string {
	words := make([]string, n)
	for i := range words {
		words[i] = fmt.Sprintf("站%06d", i)
	}
	rand.New(rand.NewSource(20261129)).Shuffle(n, func(i, j int) { words[i], words[j] = words[j], words[i] })
	return words
}

func linearPrefix(words []string, prefix string, limit int) []string {
	found := make(map[string]struct{})
	for _, word := range words {
		if strings.HasPrefix(word, prefix) {
			found[word] = struct{}{}
		}
	}
	result := make([]string, 0, len(found))
	for word := range found {
		result = append(result, word)
	}
	sort.Strings(result)
	return result[:min(limit, len(result))]
}

func BenchmarkTrieExperiment(b *testing.B) {
	for _, n := range []int{100, 1000, 10000, 100000} {
		words := experimentWords(n)
		tree := NewTrie()
		for _, word := range words {
			tree.Insert(word)
		}
		b.Run(fmt.Sprintf("Build/n=%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				index := NewTrie()
				for _, word := range words {
					index.Insert(word)
				}
			}
		})
		for _, query := range []struct{ name, prefix string }{{"broad", "站"}, {"narrow", fmt.Sprintf("站%05d", n/20)}, {"miss", "不存在"}} {
			want := linearPrefix(words, query.prefix, 10)
			if !reflect.DeepEqual(tree.SearchPrefix(query.prefix, 10), want) {
				b.Fatal("Trie reference mismatch")
			}
			b.Run(fmt.Sprintf("Trie/n=%d/q=%s", n, query.name), func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					if len(tree.SearchPrefix(query.prefix, 10)) != len(want) {
						b.Fatal("count")
					}
				}
			})
			b.Run(fmt.Sprintf("Linear/n=%d/q=%s", n, query.name), func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					if len(linearPrefix(words, query.prefix, 10)) != len(want) {
						b.Fatal("count")
					}
				}
			})
		}
	}
}

func BenchmarkBitmapExperiment(b *testing.B) {
	for _, n := range []int{64, 65, 100, 1000, 10000} {
		bitmap := NewBitmap(n)
		for i := 0; i < n-3; i++ {
			bitmap.Set(i)
		}
		b.Run(fmt.Sprintf("Allocate/n=%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				indices, ok := bitmap.Allocate(3)
				if !ok {
					b.Fatal("allocate")
				}
				for _, index := range indices {
					bitmap.Clear(index)
				}
			}
		})
		b.Run(fmt.Sprintf("Test/n=%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if !bitmap.Test((n - 4) / 2) {
					b.Fatal("bit")
				}
			}
		})
	}
}

func TestBitmapStorage(t *testing.T) {
	for _, n := range []int{64, 65, 100, 1000, 10000} {
		b := NewBitmap(n)
		t.Logf("capacity=%d words=%d bitmap_payload_bytes=%d bool_payload_bytes=%d (slice headers excluded)", n, len(b.data), len(b.data)*8, n)
		if len(b.data) != (n+63)/64 {
			t.Fatal(n)
		}
	}
}

func BenchmarkRingExperiment(b *testing.B) {
	for _, capacity := range []int{5, 64, 1024} {
		q := NewRingQueue[int](capacity)
		b.Run(fmt.Sprintf("Pair/capacity=%d", capacity), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if !q.Enqueue(i) {
					b.Fatal("enqueue")
				}
				if v, ok := q.Dequeue(); !ok || v != i {
					b.Fatal(v)
				}
			}
		})
	}
}
