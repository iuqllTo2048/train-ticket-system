package workerpool

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestTwentyTasksThreeWorkers(t *testing.T) {
	pool := NewWorkerPool(3, 24)
	var active, maximum, completed atomic.Int32
	started := make(chan struct{}, 20)
	release := make(chan struct{})
	for i := 0; i < 20; i++ {
		if !pool.Submit(func() {
			current := active.Add(1)
			for old := maximum.Load(); current > old; old = maximum.Load() {
				if maximum.CompareAndSwap(old, current) {
					break
				}
			}
			started <- struct{}{}
			<-release
			active.Add(-1)
			completed.Add(1)
		}) {
			t.Fatal("submission rejected")
		}
	}
	for i := 0; i < 3; i++ {
		select {
		case <-started:
		case <-time.After(3 * time.Second):
			close(release)
			pool.Shutdown()
			t.Fatal("worker start timeout")
		}
	}
	if maximum.Load() != 3 || active.Load() != 3 {
		close(release)
		pool.Shutdown()
		t.Fatal("did not reach 3")
	}
	done := make(chan struct{})
	go func() { pool.Shutdown(); close(done) }()
	select {
	case <-done:
		t.Error("Shutdown returned before release")
	default:
	}
	close(release)
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("shutdown timeout")
	}
	if maximum.Load() != 3 || completed.Load() != 20 || active.Load() != 0 {
		t.Fatal(maximum.Load(), completed.Load(), active.Load())
	}
	if pool.Submit(func() {}) {
		t.Fatal("closed pool accepted")
	}
	t.Logf("workers=3 accepted=20 max_running=%d completed=%d active=%d", maximum.Load(), completed.Load(), active.Load())
}
