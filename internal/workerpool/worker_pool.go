package workerpool

import (
	"log"
	"runtime/debug"
	"sync"

	"example.com/train-ticket-system/backend-app/internal/datastructure"
)

// Task 表示一个可以被 Worker 执行的任务。
type Task func()

// TaskMetadata 任务的身份信息。
type TaskMetadata struct {
	ID   uint64 `json:"id"`
	Name string `json:"name"`
}

// queuedTask 队列中实际存储的任务。
type queuedTask struct {
	Metadata TaskMetadata
	Run      Task
}

type WorkerPool struct {
	queue   *datastructure.BlockingQueue[queuedTask]
	workers sync.WaitGroup

	stateMu      sync.RWMutex
	workerStates []WorkerState
}

// NewWorkerPool 创建工作协程池并立即启动 Worker。
func NewWorkerPool(
	workerCount, queueCapacity int,
) *WorkerPool {

	if workerCount <= 0 {
		panic("worker count must be greater than 0")
	}

	pool := &WorkerPool{
		queue: datastructure.NewBlockingQueue[queuedTask](
			queueCapacity,
		),
		workerStates: make([]WorkerState, workerCount),
	}

	// 初始化全部 Worker 的状态。
	for i := 0; i < workerCount; i++ {
		pool.workerStates[i] = WorkerState{
			ID:     i + 1,
			Status: "idle",
		}
	}

	pool.workers.Add(workerCount)

	for i := 0; i < workerCount; i++ {
		go pool.worker(i)
	}

	return pool
}

// Submit 提交没有指定任务元数据的普通任务。
func (p *WorkerPool) Submit(task Task) bool {
	return p.SubmitWithMetadata(0, "anonymous", task)
}

// SubmitWithMetadata 提交带有身份信息的任务。
func (p *WorkerPool) SubmitWithMetadata(
	id uint64,
	name string,
	task Task,
) bool {

	if task == nil {
		return false
	}

	item := queuedTask{
		Metadata: TaskMetadata{
			ID:   id,
			Name: name,
		},
		Run: task,
	}

	return p.queue.Enqueue(item)
}

// Shutdown 停止接收新任务，并等待所有已接收的任务执行结束。
// 应由池的使用方调用。Worker 正在执行的任务不能调用同一个池的 Shutdown。
func (p *WorkerPool) Shutdown() {
	p.queue.Close()
	p.workers.Wait()
}

func (p *WorkerPool) worker(index int) {
	defer p.workers.Done()

	defer p.setWorkerState(index, "stopped", nil)

	for {
		item, ok := p.queue.Dequeue()

		if !ok {
			return
		}

		// 记录当前正在执行的任务。
		metadata := item.Metadata

		p.setWorkerState(index, "running", &metadata)

		// 执行真实业务函数。
		runTask(item.Run)

		// 执行结束，恢复空闲状态。
		p.setWorkerState(index, "idle", nil)
	}
}

func runTask(task Task) {
	defer func() {
		if recovered := recover(); recovered != nil {
			log.Printf("worker task panic: %v\n%s", recovered, debug.Stack())
		}
	}()

	task()
}

func extractMetadata(
	tasks []queuedTask,
) []*TaskMetadata {

	result := make([]*TaskMetadata, len(tasks))

	for i, item := range tasks {

		if item.Run == nil {
			continue
		}

		metadata := item.Metadata

		result[i] = &metadata
	}

	return result
}

// QueueSnapshot 获取可用于 JSON 序列化的队列快照。
func (p *WorkerPool) QueueSnapshot() datastructure.BlockingQueueState[*TaskMetadata] {

	state := p.queue.StateSnapshot()

	ring := state.Queue

	return datastructure.BlockingQueueState[*TaskMetadata]{
		Closed: state.Closed,

		Queue: datastructure.RingQueueState[*TaskMetadata]{
			Physical: extractMetadata(ring.Physical),
			Logical:  extractMetadata(ring.Logical),

			Head:     ring.Head,
			Tail:     ring.Tail,
			Size:     ring.Size,
			Capacity: ring.Capacity,
		},
	}
}

type WorkerState struct {
	ID     int           `json:"id"`
	Status string        `json:"status"`
	Task   *TaskMetadata `json:"task"`
}

func (p *WorkerPool) setWorkerState(
	index int,
	status string,
	task *TaskMetadata,
) {
	p.stateMu.Lock()
	defer p.stateMu.Unlock()

	p.workerStates[index].Status = status
	p.workerStates[index].Task = task
}

func (p *WorkerPool) WorkersSnapshot() []WorkerState {
	p.stateMu.RLock()
	defer p.stateMu.RUnlock()

	result := make([]WorkerState, len(p.workerStates))

	for i, state := range p.workerStates {
		result[i] = state

		if state.Task != nil {
			metadata := *state.Task
			result[i].Task = &metadata
		}
	}

	return result
}
