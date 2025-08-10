package chapter2

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// 打印奇偶数
func PrintOdd_even() {
	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		for i := 1; i <= 10; i += 2 {
			fmt.Printf("协程 1 打印奇数：%v\n", i)
			time.Sleep(100 * time.Millisecond)
		}
		wg.Done()
	}()

	wg.Add(1)
	go func() {
		for i := 2; i <= 10; i += 2 {
			fmt.Printf("协程 2 打印偶数：%v\n", i)
			time.Sleep(100 * time.Millisecond)
		}
		wg.Done()
	}()

	wg.Wait()
}

type Task struct {
	ID     uint32
	Job    func()
	Result chan Result
}

type Result struct {
	TaskID    uint32
	StartTime time.Time
	EndTime   time.Time
	Duration  time.Duration
}

type Scheduler struct {
	taskQueue   chan Task
	workerPool  chan struct{}
	wg          sync.WaitGroup
	nextTaskID  atomic.Uint32
	results     []Result
	resultsLock sync.Mutex
}

func NewScheduler(workerNum, queueSize int) *Scheduler {
	return &Scheduler{
		taskQueue:  make(chan Task, queueSize),
		workerPool: make(chan struct{}, workerNum),
	}
}

func (s *Scheduler) Submit(job func()) {
	taskID := s.nextTaskID.Add(1)
	resultCh := make(chan Result, 1)

	s.taskQueue <- Task{
		ID:     taskID,
		Job:    job,
		Result: resultCh,
	}
}

func (s *Scheduler) worker() {
	defer s.wg.Done()
	for task := range s.taskQueue {
		s.workerPool <- struct{}{} // 占用一个协程槽位

		start := time.Now()
		task.Job()
		end := time.Now()

		task.Result <- Result{
			TaskID:    task.ID,
			StartTime: start,
			EndTime:   end,
			Duration:  end.Sub(start),
		}
		<-s.workerPool

		s.resultsLock.Lock()
		s.results = append(s.results, <-task.Result)
		s.resultsLock.Unlock()
		close(task.Result)
	}
}

func (s *Scheduler) Start() {
	s.wg.Add(cap(s.workerPool))
	for i := 0; i < cap(s.workerPool); i++ {
		go s.worker()
	}
}

func (s *Scheduler) Stop() []Result {
	close(s.taskQueue)
	s.wg.Wait()
	return s.results
}
