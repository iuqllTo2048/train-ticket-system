package taskmanager

import (
	"example.com/train-ticket-system/backend-app/internal/workerpool"
	"testing"
	"time"
)

func TestTaskResultAndQueries(t *testing.T) {
	pool := workerpool.NewWorkerPool(1, 2)
	manager := NewTaskManager(pool)
	started, release := make(chan struct{}), make(chan struct{})
	first, err := manager.SubmitWithResult("first", func() (string, error) { close(started); <-release; return "ORD-RESULT", nil })
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		close(release)
		pool.Shutdown()
		t.Fatal("start timeout")
	}
	second, err := manager.Submit("second", func() error { return nil })
	if err != nil {
		close(release)
		pool.Shutdown()
		t.Fatal(err)
	}
	running, _ := manager.GetTask(first)
	pending, _ := manager.GetTask(second)
	if first == second || running.Status != TaskRunning || pending.Status != TaskPending {
		t.Error(first, second, running.Status, pending.Status)
	}
	if _, ok := manager.GetTask(999999); ok {
		t.Error("missing task found")
	}
	close(release)
	pool.Shutdown()
	result, _ := manager.GetTask(first)
	repeat, _ := manager.GetTask(first)
	if result.Status != TaskCompleted || result.ResultRef != "ORD-RESULT" || result != repeat {
		t.Fatal(result)
	}
	t.Logf("unique IDs=%d,%d running=%s pending=%s completed=%s result=%s missing=false", first, second, running.Status, pending.Status, result.Status, result.ResultRef)
}
