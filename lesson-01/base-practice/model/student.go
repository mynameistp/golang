package model

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	GenderMan   = "男"
	GenderWoman = "女"
)

const (
	LevelVeryGood = "优秀"
	LevelGood     = "良好"
	LevelPass     = "及格"
	LevelFail     = "不及格"
)

var (
	ErrEmptyName    = errors.New("姓名不能为空")
	ErrInvalidAge   = errors.New("年龄必须在 1 到 120 之间")
	ErrInvalidGen   = errors.New("性别只能是 男 或 女")
	ErrInvalidScore = errors.New("成绩必须在 0 到 100 之间")
	ErrInvalidMajor = errors.New("专业不能为空")
)

type Student struct {
	Id         int     `json:"id"`          // 学号
	Name       string  `json:"name"`        // 姓名
	Gender     string  `json:"gender"`      // 性别
	Age        int     `json:"age"`         // 年龄
	Major      string  `json:"major"`       // 专业
	Score      float64 `json:"score"`       // 分数
	CreateTime string  `json:"create_time"` // 创建时间
}

func NewStudent(name string, gender string, age int, major string, score float64) *Student {

	return &Student{
		Name:       name,
		Gender:     gender,
		Age:        age,
		Major:      major,
		Score:      score,
		CreateTime: time.Now().Format("2006-01-02 15:04:05"),
	}
}

func (s *Student) String() string {
	return fmt.Sprintf("Student{Id: %d, Name: %s, Gender: %s, Age: %d, Major: %s, Score: %f, CreateTime: %s}",
		s.Id, s.Name, s.Gender, s.Age, s.Major, s.Score, s.CreateTime)
}

func (s *Student) Validate() error {
	s.Name = strings.TrimSpace(s.Name)
	s.Major = strings.TrimSpace(s.Major)

	switch {
	case s.Name == "":
		return ErrEmptyName

	case s.Age < 1 || s.Age > 120:
		return ErrInvalidAge

	case s.Gender != GenderMan && s.Gender != GenderWoman:
		return ErrInvalidGen

	case s.Major == "":
		return ErrInvalidMajor

	case s.Score < 0 || s.Score > 100:
		return ErrInvalidScore

	default:
		return nil
	}
}

func (s Student) Level() string {
	switch {
	case s.Score >= 90:
		return LevelVeryGood
	case s.Score >= 80:
		return LevelGood
	case s.Score >= 60:
		return LevelPass
	default:
		return LevelFail
	}
}
