package logger

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const (
	// DefaultMaxSize 单个日志文件的大小上限，默认 16MB。
	DefaultMaxSize int64 = 16 << 20
	// DefaultMaxBackups 保留的历史日志文件个数。
	DefaultMaxBackups = 5
	// DefaultTimeFormat 日志行首时间戳格式。
	DefaultTimeFormat = "2026-01-02 15:04:05.000"
)

type Option func(f *FileLogger)

func WithLevel(l Level) Option {
	return func(f *FileLogger) { f.level = l }
}

func WithMaxSize(maxSize int64) Option {
	return func(f *FileLogger) { f.maxSize = maxSize }
}

func WithMaxBackups(maxBackup int) Option {
	return func(f *FileLogger) { f.maxBackups = maxBackup }
}

func WithConsole(console bool) Option {
	return func(f *FileLogger) { f.console = console }
}

func WithTimeFormat(format string) Option {
	return func(f *FileLogger) { f.timeFormat = format }
}

type FileLogger struct {
	mu    sync.Mutex
	level Level
	file  *os.File
	size  int64
	path  string

	maxSize    int64
	maxBackups int
	console    bool
	timeFormat string
	close      bool

	err error
}

func NewFileLogger(path string, opts ...Option) (*FileLogger, error) {
	if path == "" {
		return nil, fmt.Errorf("logger: 日志文件路径不能为空")
	}

	log := &FileLogger{
		level:      InfoLevel,
		maxSize:    DefaultMaxSize,
		maxBackups: DefaultMaxBackups,
		timeFormat: DefaultTimeFormat,
		path:       path,
	}

	for _, opt := range opts {
		opt(log)
	}

	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("logger: 创建日志目录失败: %w", err)
		}
	}

	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, fmt.Errorf("logger: 打开日志文件失败: %w", err)
	}

	log.file = file

	if info, err := file.Stat(); err == nil {
		log.size = info.Size()
	}
	return log, nil
}

func (log *FileLogger) Debug(format string, args ...any) {
	log.log(DebugLevel, format, args...)
}

func (log *FileLogger) Info(format string, args ...any) {
	log.log(InfoLevel, format, args...)
}

func (log *FileLogger) Warn(format string, args ...any) {
	log.log(WarnLevel, format, args...)
}

func (log *FileLogger) Error(format string, args ...any) {
	log.log(ErrorLevel, format, args...)
}

func (log *FileLogger) SetLevel(l Level) {
	log.mu.Lock()
	defer log.mu.Unlock()
	log.level = l
}

func (log *FileLogger) Level() Level {
	log.mu.Lock()
	defer log.mu.Unlock()
	return log.level
}

func (log *FileLogger) Close() error {
	log.mu.Lock()
	defer log.mu.Unlock()

	if log.close {
		return log.err
	}

	if log.file == nil {
		return log.err
	}

	err := log.file.Close()

	log.file = nil
	if err != nil {
		return err
	}

	return log.err
}

func (f *FileLogger) log(level Level, format string, args ...any) {
	f.mu.Lock()
	defer f.mu.Unlock()

	if f.close || level < f.level {
		return
	}

	line := fmt.Sprintf("%s [%s] %s\n",
		time.Now().Format(f.timeFormat),
		level,
		fmt.Sprintf(format, args...),
	)

	if f.console {
		fmt.Println(line)
	}

	if f.file == nil {
		if f.err != nil {
			fmt.Fprintf(os.Stderr, "logger: 日志文件不可用，本条日志只输出了终端: %v\n", f.err)
		}
		return
	}

	if f.maxSize > 0 && f.size+int64(len(line)) > f.maxSize {
		// 轮转
		f.rotateLocked()
		if f.file == nil {
			return
		}

	}

	fileSize, err := f.file.WriteString(line)
	if err != nil {
		fmt.Fprintf(os.Stderr, "logger: 写入日志失败: %v\n", err)
		return
	}

	f.size += int64(fileSize)
}

// 轮回日志
func (f *FileLogger) rotateLocked() {
	if f.file != nil {
		_ = f.file.Close()
		f.file = nil
	}

	// 不保留历史文件：直接清空当前文件重新开始。
	if f.maxBackups <= 0 {
		_ = os.Remove(f.path)
		file, err := os.OpenFile(f.path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
		if err != nil {
			f.err = err
			fmt.Fprintf(os.Stderr, "logger: 重新打开日志文件失败: %v\n", err)
			return
		}
		f.file = file
		f.size = 0
		return
	}

	// 删掉最旧的那份，避免文件无限增长。
	_ = os.Remove(fmt.Sprintf("%s.%d", f.path, f.maxBackups))
	for i := f.maxBackups - 1; i >= 1; i-- {
		src := fmt.Sprintf("%s.%d", f.path, i)
		dst := fmt.Sprintf("%s.%d", f.path, i+1)
		if _, err := os.Stat(src); err == nil {
			_ = os.Rename(src, dst)
		}
	}

	renamed := false
	if err := os.Rename(f.path, f.path+".1"); err != nil {
		// 轮转失败就退回追加写同一个文件，不丢日志。
		fmt.Fprintf(os.Stderr, "logger: 轮转日志文件失败: %v\n", err)
	} else {
		renamed = true
	}

	file, err := os.OpenFile(f.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		f.err = err
		fmt.Fprintf(os.Stderr, "logger: 重新打开日志文件失败: %v\n", err)
		return
	}

	f.file = file

	if renamed {
		f.size = 0
		return
	}

	if info, err := file.Stat(); err != nil {
		f.size = info.Size()
	}

}
