package store

import (
	"errors"

	"github.com/mynameistp/golang/lesson-01/base-practice/model"
)

// 存储层的错误。
var (
	// ErrNotFound 学生不存在。
	ErrNotFound = errors.New("学生不存在")
	// ErrDuplicate 学生已存在。
	ErrDuplicate = errors.New("学生已存在")
)

type StudentStore interface {
	// 获取所有学生信息
	List() []model.Student
	// 根据学号获取学生信息
	GetById(id int) (model.Student, bool)
	//添加学生
	Add(s model.Student) (model.Student, error)
	// 更新学生信息
	Update(s model.Student) error
	// 删除学生
	Delete(id int) error
}
