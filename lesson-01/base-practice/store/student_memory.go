package store

import (
	"sort"
	"sync"

	"github.com/mynameistp/golang/lesson-01/base-practice/model"
)

type MemoryStroe struct {
	mu       sync.RWMutex
	students map[int]model.Student
	nextId   int
}

func NewMemoryStroe() *MemoryStroe {
	return &MemoryStroe{
		students: make(map[int]model.Student),
		nextId:   1,
	}
}

// List 返回全部学生，按 ID 升序。
func (m *MemoryStroe) List() []model.Student {
	m.mu.RLock()
	defer m.mu.RUnlock()

	list := make([]model.Student, 0, len(m.students))
	for _, s := range m.students {
		list = append(list, s)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Id < list[j].Id })
	return list
}

// Get 按 ID 查询。
func (m *MemoryStroe) GetById(id int) (model.Student, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	s, ok := m.students[id]
	return s, ok
}

// Add 新增学生并分配自增 ID。
func (m *MemoryStroe) Add(s model.Student) (model.Student, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	s.Id = m.nextId
	m.nextId++
	m.students[s.Id] = s
	return s, nil
}

// Update 覆盖式更新。
func (m *MemoryStroe) Update(s model.Student) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.students[s.Id]; !ok {
		return ErrNotFound
	}
	m.students[s.Id] = s
	return nil
}

// Delete 删除学生。
func (m *MemoryStroe) Delete(id int) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.students[id]; !ok {
		return ErrNotFound
	}
	delete(m.students, id)
	return nil
}
