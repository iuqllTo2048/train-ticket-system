package datastructure

import (
	"fmt"
	"math/rand"
	"reflect"
	"sort"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// Wait 等待 bubble 内的协程进入持久阻塞状态，不用固定 Sleep 推测。
func TestBlockingConditionSynchronization(t *testing.T) {
	for _, producer := range []bool{true, false} {
		for _, closeQueue := range []bool{true, false} {
			t.Run(fmt.Sprintf("producer=%t/close=%t", producer, closeQueue), func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					q := NewBlockingQueue[int](1)
					if producer {
						q.Enqueue(10)
					}
					var done, accepted bool
					go func() {
						if producer {
							accepted = q.Enqueue(20)
						} else {
							var v int
							v, accepted = q.Dequeue()
							if accepted && v != 20 {
								t.Errorf("got %d", v)
							}
						}
						done = true
					}()
					synctest.Wait()
					if done {
						t.Fatal("operation returned before queue condition changed")
					}
					if closeQueue {
						q.Close()
					} else if producer {
						q.Dequeue()
					} else {
						q.Enqueue(20)
					}
					synctest.Wait()
					if !done || accepted == closeQueue {
						t.Fatal("incorrect wake result", done, accepted)
					}
					if producer {
						value, ok := q.Dequeue()
						want := 20
						if closeQueue {
							want = 10
						}
						if !ok || value != want {
							t.Fatal("drain mismatch", value, ok)
						}
					}
					q.Close()
					t.Logf("durably blocked=true awakened=true accepted=%t", accepted)
				})
			})
		}
	}
}

func TestTrieContracts(t *testing.T) {
	tree := NewTrie()
	for _, word := range []string{"成都", "成都东", "成都南", "成都市域站", "重庆北", "重庆西", "Chengdu", "Chongqing", "成都东"} {
		tree.Insert(word)
	}
	for _, row := range []struct {
		id, prefix string
		limit      int
		want       []string
	}{
		{"TR-01", "成都", 10, []string{"成都", "成都东", "成都南", "成都市域站"}},
		{"TR-03", "成都市", 10, []string{"成都市域站"}},
		{"TR-04", "Ch", 10, []string{"Chengdu", "Chongqing"}},
		{"TR-05", "不存在", 10, []string{}},
		{"TR-06", "成都", 2, []string{"成都", "成都东"}},
		{"TR-07", "成都东", 10, []string{"成都东"}},
		{"TR-08", "", 20, []string{"Chengdu", "Chongqing", "成都", "成都东", "成都南", "成都市域站", "重庆北", "重庆西"}},
		{"TR-09", "成都", 0, []string{}},
		{"TR-09-negative", "成都", -1, []string{}},
	} {
		t.Run(row.id, func(t *testing.T) {
			got := tree.SearchPrefix(row.prefix, row.limit)
			if !reflect.DeepEqual(got, row.want) {
				t.Fatalf("got %v want %v", got, row.want)
			}
			t.Logf("prefix=%q limit=%d result=%v", row.prefix, row.limit, got)
		})
	}
	t.Run("TR-02", func(t *testing.T) {
		if !tree.Search("成都东") || tree.Search("成") {
			t.Fatal("complete word contract violated")
		}
		t.Log("成都东=true 成=false")
	})
}

func TestHeapContracts(t *testing.T) {
	h := NewHeap(func(a, b int) bool { return a < b })
	t.Run("empty", func(t *testing.T) {
		_, pop := h.Pop()
		_, peek := h.Peek()
		if pop || peek {
			t.Fatal("empty heap returned an element")
		}
		t.Log("Pop=false Peek=false")
	})
	t.Run("single-peek", func(t *testing.T) {
		h.Push(7)
		a, ok := h.Peek()
		if !ok || a != 7 || h.Len() != 1 {
			t.Fatal("peek mutated heap")
		}
		b, ok := h.Pop()
		if !ok || b != 7 || h.Len() != 0 {
			t.Fatal("single pop")
		}
		t.Log("Peek=7 Len=1 Pop=7 Len=0")
	})
	t.Run("seeded-duplicates", func(t *testing.T) {
		rng := rand.New(rand.NewSource(20261129))
		want := make([]int, 1000)
		for i := range want {
			want[i] = rng.Intn(100)
			h.Push(want[i])
		}
		sort.Ints(want)
		for i, value := range want {
			got, ok := h.Pop()
			if !ok || got != value {
				t.Fatalf("position %d got=%d want=%d", i, got, value)
			}
		}
		t.Log("seed=20261129 1000 Push/Pop including ties matched sort.Ints")
	})
}

func TestBitmapContracts(t *testing.T) {
	t.Run("BM-01", func(t *testing.T) {
		b := NewBitmap(100)
		if len(b.data) != 2 || b.CountFree() != 100 {
			t.Fatal("initial storage/free mismatch")
		}
		t.Log("capacity=100 uint64_words=2 free=100")
	})
	t.Run("BM-02-05", func(t *testing.T) {
		b := NewBitmap(100)
		for _, i := range []int{0, 63, 64, 99} {
			b.Set(i)
			if !b.Test(i) {
				t.Fatal(i)
			}
		}
		for _, i := range []int{0, 63, 64, 99} {
			b.Clear(i)
			if b.Test(i) {
				t.Fatal(i)
			}
		}
		if b.CountFree() != 100 {
			t.Fatal("clear affected other bits")
		}
		t.Log("indices 0,63,64,99 set/test/clear passed; free=100")
	})
	t.Run("BM-06-08", func(t *testing.T) {
		b := NewBitmap(8)
		for _, i := range []int{1, 3, 4} {
			b.Set(i)
		}
		got, ok := b.Allocate(2)
		if !ok || !reflect.DeepEqual(got, []int{0, 2}) {
			t.Fatal(got, ok)
		}
		before := b.Snapshot()
		if _, ok := b.Allocate(4); ok || !reflect.DeepEqual(before, b.Snapshot()) {
			t.Fatal("partial allocation")
		}
		t.Log("occupied seats=2,4,5 allocated indices=0,2; insufficient allocation unchanged")
	})
	t.Run("BM-09", func(t *testing.T) {
		b := NewBitmap(65)
		for _, n := range []int{-1, 0, 66} {
			if _, ok := b.Allocate(n); ok || b.CountFree() != 65 {
				t.Fatal(n)
			}
		}
		for _, index := range []int{-1, 65} {
			for _, op := range []func(int){b.Set, b.Clear, func(i int) { b.Test(i) }} {
				func() {
					defer func() {
						if recover() == nil {
							t.Errorf("expected panic at index %d", index)
						}
					}()
					op(index)
				}()
			}
		}
		func() {
			defer func() {
				if recover() == nil {
					t.Error("negative size must panic")
				}
			}()
			NewBitmap(-1)
		}()
		t.Log("invalid quantities unchanged; invalid indices and size panic")
	})
}

func TestRingPhysicalWrap(t *testing.T) {
	q := NewRingQueue[int](5)
	for _, v := range []int{10, 20, 30, 40, 50} {
		q.Enqueue(v)
	}
	q.Dequeue()
	q.Dequeue()
	q.Enqueue(60)
	q.Enqueue(70)
	s := q.StateSnapshot()
	if !reflect.DeepEqual(s.Physical, []int{60, 70, 30, 40, 50}) || !reflect.DeepEqual(s.Logical, []int{30, 40, 50, 60, 70}) || s.Head != 2 || s.Tail != 2 || s.Size != 5 {
		t.Fatal(s)
	}
	t.Logf("physical=%v logical=%v head=%d tail=%d size=%d", s.Physical, s.Logical, s.Head, s.Tail, s.Size)
	for i := 0; i < 5; i++ {
		q.Dequeue()
	}
	if q.head != q.tail || !q.IsEmpty() {
		t.Fatal("head=tail empty ambiguity")
	}
	for _, capacity := range []int{0, -1} {
		func() {
			defer func() {
				if recover() == nil {
					t.Error("expected invalid capacity panic")
				}
			}()
			NewRingQueue[int](capacity)
		}()
	}
	t.Log("head=tail distinguished by size; capacity 0,-1 panic")
}

func waitResult[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case result := <-ch:
		return result
	case <-time.After(3 * time.Second):
		t.Fatal("operation did not finish")
	}
	var zero T
	return zero
}

func TestBlockingCloseWaiters(t *testing.T) {
	for _, producer := range []bool{true, false} {
		t.Run(fmt.Sprintf("producer=%t", producer), func(t *testing.T) {
			q := NewBlockingQueue[int](1)
			if producer {
				q.Enqueue(1)
			}
			started := make(chan struct{})
			done := make(chan bool, 1)
			go func() {
				close(started)
				if producer {
					done <- q.Enqueue(2)
				} else {
					_, ok := q.Dequeue()
					done <- ok
				}
			}()
			waitResult(t, started)
			q.Close()
			if waitResult(t, done) {
				t.Fatal("closed waiter succeeded")
			}
			if q.Enqueue(9) {
				t.Fatal("closed queue accepted")
			}
			if producer {
				v, ok := q.Dequeue()
				if !ok || v != 1 {
					t.Fatal("failed to drain")
				}
			}
			_, ok := q.Dequeue()
			if ok {
				t.Fatal("closed empty dequeue")
			}
			t.Log("attempt signalled; Close woke/completed caller; closed Enqueue=false; drained existing item")
		})
	}
}

func TestBlockingMultiProducerConsumer(t *testing.T) {
	q := NewBlockingQueue[int](7)
	result := make(chan int, 400)
	var producers, consumers sync.WaitGroup
	for i := 0; i < 4; i++ {
		consumers.Add(1)
		go func() {
			defer consumers.Done()
			for {
				v, ok := q.Dequeue()
				if !ok {
					return
				}
				result <- v
			}
		}()
		producers.Add(1)
		go func(id int) {
			defer producers.Done()
			for j := 0; j < 100; j++ {
				if !q.Enqueue(id*100 + j) {
					return
				}
			}
		}(i)
	}
	done := make(chan struct{})
	go func() { producers.Wait(); q.Close(); consumers.Wait(); close(result); close(done) }()
	waitResult(t, done)
	counts := make(map[int]int)
	for v := range result {
		counts[v]++
	}
	for i := 0; i < 400; i++ {
		if counts[i] != 1 {
			t.Fatalf("value=%d count=%d", i, counts[i])
		}
	}
	t.Log("produced=400 consumed=400 missing=0 duplicate=0")
}
