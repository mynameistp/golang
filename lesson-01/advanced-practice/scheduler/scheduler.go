package scheduler

import (
	"container/heap"
	"context"
	"errors"
	"runtime"
	"sync"
	"time"

	"github.com/mynameistp/golang/lesson-01/advanced-practice/logger"
)

// ErrStopped 表示调度器已关闭，不再接受新任务。
var ErrStopped = errors.New("scheduler: 调度器已关闭")

type Option func(*Scheduler)

// WithWorkers 设置 worker 数量，默认 runtime.NumCPU()。
func WithWorkers(n int) Option {
	return func(s *Scheduler) { s.workers = n }
}

// WithQueueSize 设置待执行队列容量，默认 64。队列越小背压越强。
func WithQueueSize(n int) Option {
	return func(s *Scheduler) { s.queueSize = n }
}

// WithLogger 设置日志器，默认不输出任何日志。
func WithLogger(l logger.Logger) Option {
	return func(s *Scheduler) { s.log = l }
}

// WithErrorHandler 设置任务最终失败（重试耗尽）的回调。
func WithErrorHandler(fn func(id uint64, name string, err error)) Option {
	return func(s *Scheduler) { s.onError = fn }
}

// Stats 返回调度器的运行统计。
type Stats struct {
	Tasks    int // 注册的任务总数
	Running  int // 正在执行的任务数
	Queued   int // 队列中等待执行的任务数
	Runs     int // 累计触发次数
	Failures int // 累计最终失败次数
}

type Scheduler struct {
	mu sync.Mutex // 互斥锁：保护下面所有字段，堆与统计信息的读写都必须在锁内完成

	tasks map[uint64]*Task // 任务表：taskID -> 任务，用于查询、取消和统计

	heap taskHeap // 最小堆：按 next（下次触发时间）排序，堆顶是最早到期的任务
	seq  uint64   // 任务 ID 自增序列号，保证 taskID 全局唯一且单调递增

	workers   int                                     // worker 数量：决定并发执行任务的上限
	queueSize int                                     // 待执行队列容量：越小背压越强，队列满时新任务被推迟
	log       logger.Logger                           // 日志器：输出调度过程中的事件
	onError   func(id uint64, name string, err error) // 错误回调：任务重试耗尽后触发

	queue   chan *Task // 执行队列：FIFO，worker 从这里取任务真正执行
	started bool       // 是否已启动：保证 Start 幂等，重复调用不会重复拉起 goroutine
	stopped bool       // 是否已关闭：关闭后不再接受新任务，并让所有任务收到取消信号

	wake chan struct{} // 唤醒信号：注册新任务后通知时序循环重新计算下次触发时间
	quit chan struct{} // 退出信号：关闭时广播，让时序循环和 worker 退出

	rootCtx    context.Context    // 根上下文：所有任务上下文的父级，取消它会连带取消全部任务
	rootCancel context.CancelFunc // 根上下文的取消函数

	timingWg sync.WaitGroup // 时序循环的等待组：保证关闭前不会再有新任务入队
	workerWg sync.WaitGroup // worker 的等待组：所有 worker 退出后才算真正关闭完成
	pending  sync.WaitGroup // 已投递但未执行完的任务计数：用于统计排队/执行中的任务数
}

func New(opts ...Option) *Scheduler {

	s := &Scheduler{
		tasks:     make(map[uint64]*Task),
		workers:   runtime.NumCPU(),
		queueSize: 64,
		log:       &logger.FileLogger{},
		wake:      make(chan struct{}, 1),
		quit:      make(chan struct{}),
	}

	s.rootCtx, s.rootCancel = context.WithCancel(context.Background())

	for _, o := range opts {
		o(s)
	}

	if s.workers < 1 {
		s.workers = 1
	}
	if s.queueSize < 1 {
		s.queueSize = 1
	}
	s.queue = make(chan *Task, s.queueSize)
	return s
}

func (s *Scheduler) Start() {
	s.mu.Lock()
	if s.started || s.stopped {
		s.mu.Unlock()
		return
	}
	s.started = true
	for i := 0; i < s.workers; i++ {
		s.workerWg.Add(1)
		go s.worker()
	}

	s.timingWg.Add(1)
	go s.timingLoop()
	s.mu.Unlock()
}

func (s *Scheduler) Stop() error {
	return s.Shutdown(context.Background())
}

// Stats 汇总当前调度器状态。
func (s *Scheduler) Stats() Stats {
	s.mu.Lock()
	defer s.mu.Unlock()
	st := Stats{Tasks: len(s.tasks), Queued: len(s.queue)}
	for _, t := range s.tasks {
		if t.running {
			st.Running++
		}
		st.Runs += t.runs
		st.Failures += t.fails
	}
	return st
}

func (s *Scheduler) Shutdown(context context.Context) error {
	s.mu.Lock()
	if s.stopped {
		s.mu.Unlock()
		return nil
	}

	s.stopped = true
	close(s.quit)
	tasks := make([]*Task, 0, len(s.tasks))
	for _, t := range s.tasks {
		tasks = append(tasks, t)
	}
	s.mu.Unlock()

	//先停时序循环，确保不再有新任务入队
	s.timingWg.Wait()

	s.mu.Lock()
	close(s.queue)
	s.mu.Unlock()

	done := make(chan struct{})

	go func() {
		s.workerWg.Wait()
		close(done)
	}()

	select {
	case <-done:
		for _, t := range tasks {
			t.cancel()
		}
		s.rootCancel()
		s.log.Info("scheduler: 已关闭，共执行 %d 次，失败 %d 次", s.Stats().Runs, s.Stats().Failures)
		return nil
	case <-context.Done():
		// 超时：打断还在跑的任务
		s.rootCancel()
		for _, t := range tasks {
			t.cancel()
		}
		<-done
		return context.Err()
	}

}

func (s *Scheduler) timingLoop() {
	defer s.timingWg.Done()

	timer := time.NewTimer(time.Hour)
	if !timer.Stop() {
		<-timer.C
	}

	defer timer.Stop()

	for {
		now := time.Now()
		s.mu.Lock()
		if s.stopped {
			s.mu.Unlock()
			return
		}
		var due []*Task
		for s.heap.len() > 0 && !s.heap[0].next.After(now) {
			e := heap.Pop(&s.heap).(*entry)
			if e.task.ctx.Err() != nil {
				continue
			}
			due = append(due, e.task)
		}
		s.mu.Unlock()

		for _, t := range due {
			s.dispatch(t, now)
		}

		s.mu.Lock()

		wait := time.Hour
		if s.heap.len() > 0 {
			wait = max(s.heap[0].next.Sub(now), 0)
		}
		s.mu.Unlock()

		timer.Reset(wait)
		select {
		case <-timer.C:
		case <-s.wake:
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
		case <-s.quit:
			return
		}

	}

}

func (s *Scheduler) dispatch(t *Task, now time.Time) {
	s.mu.Lock()
	cancelled := t.ctx.Err() != nil
	running := t.running
	s.mu.Unlock()

	if cancelled {
		return
	}

	if running && t.skipIfRunning {
		s.rearm(t, now)
		return
	}

	if !s.submit(t) {
		s.mu.Lock()
		t.next = now.Add(10 * time.Millisecond)
		heap.Push(&s.heap, &entry{task: t, next: t.next})
		s.mu.Unlock()
		s.log.Warn("scheduler: 队列已满，任务 id=%d name=%s 推迟触发", t.id, t.name)
		return
	}
	s.rearm(t, now)
}

func (s *Scheduler) submit(t *Task) bool {
	s.pending.Add(1)
	select {
	case s.queue <- t:
		return true
	default:
		s.pending.Done()
		return false
	}
}

func (s *Scheduler) rearm(t *Task, now time.Time) {
	if t.interval > 0 && t.ctx.Err() == nil {
		s.mu.Lock()
		t.next = nextOccurrence(t.next, t.interval, now)
		heap.Push(&s.heap, &entry{task: t, next: t.next})
		s.mu.Unlock()
	}
}

// 执行队列内容
func (s *Scheduler) worker() {
	defer s.workerWg.Done()
	for t := range s.queue {
		s.execute(t)
	}
}

func (s *Scheduler) execute(t *Task) {
	defer s.pending.Done()

	s.mu.Lock()
	t.running = true
	t.runs++
	t.lastRun = time.Now()
	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		t.running = false
		s.mu.Unlock()
	}()

	var err error
	for attempt := 0; attempt <= t.retries; attempt++ {
		if attempt > 0 {
			d := t.backoff << (time.Duration(attempt) - 1)
			s.log.Info("scheduler: 任务 id=%d name=%s 第 %d 次重试，等待 %s", t.id, t.name, attempt, d)
			timer := time.NewTimer(d)
			select {
			case <-timer.C:
			case <-t.ctx.Done():
				timer.Stop()
				return
			}
		}

		err = t.runOne()
		if err == nil {
			s.log.Debug("scheduler: 任务 id=%d name=%s 执行成功（本次共尝试 %d 次）", t.id, t.name, attempt+1)
			return
		}

		if t.ctx.Err() != nil {
			return
		}
	}

	s.mu.Lock()
	t.fails++
	t.lastErr = err
	s.mu.Unlock()

	s.log.Error("scheduler: 任务 id=%d name=%s 重试 %d 次后仍失败: %v", t.id, t.name, t.retries, err)

	if s.onError != nil {
		s.onError(t.id, t.name, err)
	}

}

// After 注册一个延迟 d 后只执行一次的任务。
func (s *Scheduler) After(d time.Duration, name string, fn TaskFunc, opts ...TaskOption) (uint64, error) {
	return s.Add(name, fn, append([]TaskOption{WithDelay(d)}, opts...)...)
}

// Every 注册一个按 interval 周期执行的任务。
func (s *Scheduler) Every(interval time.Duration, name string, fn TaskFunc, opts ...TaskOption) (uint64, error) {
	return s.Add(name, fn, append([]TaskOption{WithInterval(interval)}, opts...)...)
}

// Add 注册一个任务，返回任务 ID。
// name 仅用于日志和状态展示，可以为空。
func (s *Scheduler) Add(name string, fn TaskFunc, opts ...TaskOption) (uint64, error) {
	if fn == nil {
		return 0, errors.New("scheduler: 任务函数不能为空")
	}

	s.mu.Lock()
	if s.stopped {
		s.mu.Unlock()
		return 0, ErrStopped
	}

	s.seq++
	t := &Task{
		id:   s.seq,
		name: name,
		fn:   fn,
	}
	for _, o := range opts {
		o(t)
	}
	if t.interval > 0 && t.delay <= 0 {
		t.delay = t.interval
	}
	if t.backoff <= 0 {
		t.backoff = time.Second
	}
	if t.retries < 0 {
		t.retries = 0
	}

	t.ctx, t.cancel = context.WithCancel(s.rootCtx)
	t.next = time.Now().Add(t.delay)

	s.tasks[t.id] = t
	heap.Push(&s.heap, &entry{task: t, next: t.next})
	s.mu.Unlock()

	s.log.Debug("scheduler: 已注册任务 id=%d name=%s 首次触发=%s", t.id, t.name, t.next.Format(time.TimeOnly))
	s.signal()
	return t.id, nil
}

// Cancel 取消指定任务。正在执行的任务会收到 ctx.Done() 信号。
func (s *Scheduler) Cancel(id uint64) bool {
	s.mu.Lock()
	t, ok := s.tasks[id]
	if ok {
		t.cancel()
	}
	s.mu.Unlock()
	return ok
}

// signal 唤醒时序循环，让它重新计算下一次触发时间。
func (s *Scheduler) signal() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}
