package main

import (
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/mynameistp/golang/lesson-01/advanced-practice/logger"
)

func main() {

	lg, err := logger.NewFileLogger(
		"./logs/app.log",
		logger.WithConsole(true),
		logger.WithLevel(logger.DebugLevel),
		logger.WithMaxBackups(5),
		logger.WithMaxSize(6<<20))

	if err != nil {
		fmt.Fprintln(os.Stderr, "初始化日志器失败:", err)
		return
	}

	defer func() {
		if err := lg.Close(); err != nil {
			fmt.Fprintf(os.Stderr, "日志记录器关闭失败：%v", err)
		}
	}()

	var wg sync.WaitGroup

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < 400; i++ {

				lg.Debug("worker = %d 任务执行中", id)
				if i == 100 {
					lg.Info("worker = %d 任务执行正常", id)
				}

				if i == 200 {
					lg.Warn("worker = %d 任务执行耗时警告", id)
				}

				if i == 300 {
					lg.Error("worker = %d 任务执行耗时严重", id)
				}
				time.Sleep(time.Millisecond)
			}
		}(i)
	}
	wg.Wait()
	lg.Info("全部 worker 任务结束，共写入 %d 条级别的日志", 40000)

}
