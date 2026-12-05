package logger

import (
	"fmt"
	"strings"
)

type Level uint8

const (
	DebugLevel Level = iota
	InfoLevel
	WarnLevel
	ErrorLevel
)

var levelName = [...]string{"DEBUG", "INFO", "WARN", "ERROR"}

func (l Level) String() string {

	// 判断是否合法下标
	if int(l) < len(levelName) {
		return levelName[l]
	}
	return fmt.Sprintf("LEVEL(%d)", uint(l))
}

func ParseLevel(s string) (Level, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "DEBUG":
		return DebugLevel, nil
	case "INFO":
		return InfoLevel, nil
	case "WARN", "WARNING":
		return WarnLevel, nil
	case "ERROR":
		return ErrorLevel, nil
	default:
		return InfoLevel, fmt.Errorf("logger: 未知的日志级别 %q", s)
	}
}
