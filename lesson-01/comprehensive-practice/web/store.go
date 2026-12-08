package web

import (
	"errors"
	"sort"
	"sync"
	"time"
)

// ErrTaskNotFound 表示任务不存在。
var ErrTaskNotFound = errors.New("任务不存在")

// Task 是一个待办事项。
type Task struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
}

// TaskStore 是内存里的任务仓库，用读写锁保证并发安全。
//
// 真实项目里这一层会换成数据库，接口不变即可。
type TaskStore struct {
	mu    sync.RWMutex
	seq   int
	tasks map[int]*Task
}

// NewTaskStore 创建一个空仓库。
func NewTaskStore() *TaskStore {
	return &TaskStore{tasks: make(map[int]*Task)}
}

// Create 新增一个任务，返回创建后的任务。
func (s *TaskStore) Create(title string) Task {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seq++
	task := &Task{
		ID:        s.seq,
		Title:     title,
		CreatedAt: time.Now(),
	}
	s.tasks[task.ID] = task
	return *task
}

// List 返回全部任务，按 ID 升序。
func (s *TaskStore) List() []Task {
	s.mu.RLock()
	defer s.mu.RUnlock()
	tasks := make([]Task, 0, len(s.tasks))
	for _, t := range s.tasks {
		tasks = append(tasks, *t)
	}
	sort.Slice(tasks, func(i, j int) bool { return tasks[i].ID < tasks[j].ID })
	return tasks
}

// Get 按 ID 查询任务。
func (s *TaskStore) Get(id int) (Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, ok := s.tasks[id]
	if !ok {
		return Task{}, ErrTaskNotFound
	}
	return *t, nil
}

// SetDone 更新任务的完成状态。
func (s *TaskStore) SetDone(id int, done bool) (Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.tasks[id]
	if !ok {
		return Task{}, ErrTaskNotFound
	}
	t.Done = done
	return *t, nil
}

// Delete 删除任务。
func (s *TaskStore) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.tasks[id]; !ok {
		return ErrTaskNotFound
	}
	delete(s.tasks, id)
	return nil
}

// Count 返回任务总数。
func (s *TaskStore) Count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.tasks)
}
