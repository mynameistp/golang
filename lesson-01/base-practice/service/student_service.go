package service

import (
	"errors"
	"fmt"

	"github.com/mynameistp/golang/lesson-01/base-practice/model"
	"github.com/mynameistp/golang/lesson-01/base-practice/store"
)

// ErrNotFound 学生不存在。
var ErrNotFound = store.ErrNotFound

type StudentService struct {
	store store.StudentStore
}

func NewStudentService(store store.StudentStore) *StudentService {
	return &StudentService{store: store}
}

// 获取所有学生信息
func (s *StudentService) List() []model.Student {
	return s.store.List()
}

// 新增学生
func (s *StudentService) Create(student model.Student) (model.Student, error) {
	if err := student.Validate(); err != nil {
		return model.Student{}, err
	}
	return s.store.Add(student)
}

// 根据学号获取学生信息
func (s *StudentService) GetById(id int) (model.Student, error) {
	student, ok := s.store.GetById(id)
	if !ok {
		return model.Student{}, fmt.Errorf("ID=%d: %w", id, ErrNotFound)
	}
	return student, nil
}

// 添加学生
func (s *StudentService) Add(st model.Student) (model.Student, error) {
	student, err := s.store.Add(st)
	if err != nil {
		return model.Student{}, err
	}

	if err := st.Validate(); err != nil {
		return model.Student{}, err
	}
	return student, nil
}

// 更新学生信息
func (s *StudentService) Update(st model.Student) error {
	if _, err := s.GetById(st.Id); err != nil {
		return errors.New("修改异常！")
	}
	// 校验合法性
	if err := st.Validate(); err != nil {
		return err
	}
	return s.store.Update(st)
}

// 删除
func (s *StudentService) Delete(id int) error {
	if _, err := s.GetById(id); err != nil {
		return errors.New("删除异常")
	}

	return s.store.Delete(id)
}
