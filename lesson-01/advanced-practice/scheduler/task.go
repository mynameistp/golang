package scheduler

import (
	"context"
	"time"
)

// 任务体应当尊重 ctx.Done()，否则关闭调度器时无法中断长时间运行的任务。
type TaskFunc func(ctx context.Context) error

type Task struct {
	id   uint64   // 任务id
	name string   // 任务名
	fn   TaskFunc // 执行任务的函数

	delay    time.Duration // 首次执行的延迟
	interval time.Duration // >0 表示周期重复
	retries  int           // 失败后的重试次数（总尝试次数 = retries + 1）
	backoff  time.Duration // 首次退避时长，之后按 2 的幂次翻倍
	timeout  time.Duration // 单次执行的超时，<=0 表示不限

	skipIfRunning bool // 上一次还没跑完时是否跳过本次触发

	ctx    context.Context    // 执行任务的参数
	cancel context.CancelFunc // 取消执行任务函数

	running bool
	next    time.Time
	lastRun time.Time
	runs    int
	fails   int
	lastErr error
}

// 任务装配器
type TaskOption func(*Task)

// WithDelay 设置首次执行的延迟。对周期任务，若未设置则默认等于 interval。
func WithDelay(d time.Duration) TaskOption {
	return func(t *Task) { t.delay = d }
}

// WithInterval 设置周期重复的间隔，>0 时任务会按该间隔持续触发。
func WithInterval(d time.Duration) TaskOption {
	return func(t *Task) { t.interval = d }
}

// WithRetries 设置失败后的重试次数。0 表示不重试。
func WithRetries(n int) TaskOption {
	return func(t *Task) { t.retries = n }
}

// WithBackoff 设置重试的首次退避时长，后续重试按 2 的幂次翻倍。
func WithBackoff(d time.Duration) TaskOption {
	return func(t *Task) { t.backoff = d }
}

// WithTimeout 设置单次执行的超时时间，<=0 表示不限时。
func WithTimeout(d time.Duration) TaskOption {
	return func(t *Task) { t.timeout = d }
}

// WithSkipIfRunning 设置为 true 时，若上一次执行尚未结束，本次触发直接跳过。
// 适合"上一轮还没跑完就别再叠加"的场景。
func WithSkipIfRunning(skip bool) TaskOption {
	return func(t *Task) { t.skipIfRunning = skip }
}

// 任务快照
type TaskInfo struct {
	ID        uint
	Name      string
	Next      time.Time
	LastRun   time.Time
	Runs      int
	Fails     int
	Running   bool
	Cancelled bool
	Err       error
}

// 如设置了超时时间，单次任务受超时时间影响
func (t *Task) runOne() error {
	ctx := t.ctx
	if t.timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, t.timeout)
		defer cancel()
	}
	return t.fn(ctx)
}
