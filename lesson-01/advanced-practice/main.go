package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/mynameistp/golang/lesson-01/advanced-practice/logger"
	"github.com/mynameistp/golang/lesson-01/advanced-practice/scheduler"
)

func main() {
	// --------------logger--------------
	// lg, err := logger.NewFileLogger(
	// 	"./logs/app.log",
	// 	logger.WithConsole(true),
	// 	logger.WithLevel(logger.DebugLevel),
	// 	logger.WithMaxBackups(5),
	// 	logger.WithMaxSize(6<<20))

	// if err != nil {
	// 	fmt.Fprintln(os.Stderr, "初始化日志器失败:", err)
	// 	return
	// }

	// defer func() {
	// 	if err := lg.Close(); err != nil {
	// 		fmt.Fprintf(os.Stderr, "日志记录器关闭失败：%v", err)
	// 	}
	// }()

	// var wg sync.WaitGroup

	// for i := 0; i < 10; i++ {
	// 	wg.Add(1)
	// 	go func(id int) {
	// 		defer wg.Done()
	// 		for i := 0; i < 400; i++ {

	// 			lg.Debug("worker = %d 任务执行中", id)
	// 			if i == 100 {
	// 				lg.Info("worker = %d 任务执行正常", id)
	// 			}

	// 			if i == 200 {
	// 				lg.Warn("worker = %d 任务执行耗时警告", id)
	// 			}

	// 			if i == 300 {
	// 				lg.Error("worker = %d 任务执行耗时严重", id)
	// 			}
	// 			time.Sleep(time.Millisecond)
	// 		}
	// 	}(i)
	// }
	// wg.Wait()
	// lg.Info("全部 worker 任务结束，共写入 %d 条级别的日志", 40000)

	// -----------scheduler------------
	lg, err := logger.NewFileLogger(
		"logs/app.log",
		logger.WithLevel(logger.DebugLevel),
		logger.WithConsole(true),
		logger.WithMaxSize(1<<20),
		logger.WithMaxBackups(3),
	)
	if err != nil {
		fmt.Fprintln(os.Stderr, "初始化日志器失败:", err)
		os.Exit(1)
	}
	defer func() {
		if err := lg.Close(); err != nil {
			fmt.Fprintln(os.Stderr, "关闭日志器失败:", err)
		}
	}()

	sch := scheduler.New(
		scheduler.WithWorkers(4),
		scheduler.WithQueueSize(16),
		scheduler.WithLogger(lg),
		scheduler.WithErrorHandler(func(id uint64, name string, err error) {
			lg.Error("任务 id=%d name=%s 重试耗尽: %v", id, name, err)
		}),
	)

	sch.Start()
	defer sch.Stop()

	// 1. 延迟一次性任务
	if _, err := sch.After(200*time.Millisecond, "一次性-清理临时文件", func(ctx context.Context) error {
		lg.Info("清理临时文件完成")
		return nil
	}); err != nil {
		lg.Error("注册一次性任务失败: %v", err)
	}

	// 2. 周期任务
	if _, err := sch.Every(1*time.Second, "周期-心跳上报", func(ctx context.Context) error {
		lg.Info("心跳上报")
		return nil
	}); err != nil {
		lg.Error("注册周期任务失败: %v", err)
	}

	// 3. 会失败的任务：靠重试和指数退避兜底
	var attempt int32
	if _, err := sch.Every(500*time.Millisecond, "周期-不稳定的同步", func(ctx context.Context) error {
		n := atomic.AddInt32(&attempt, 1)
		if n%3 != 0 {
			return errors.New("下游接口暂时不可用")
		}
		lg.Info("同步成功，第 %d 次尝试", n)
		return nil
	}, scheduler.WithRetries(2), scheduler.WithBackoff(200*time.Millisecond)); err != nil {
		lg.Error("注册同步任务失败: %v", err)
	}

	// 4. 有超时的任务：执行时间超过 timeout，会以 ctx 超时失败
	if _, err := sch.Every(700*time.Millisecond, "周期-外部调用", func(ctx context.Context) error {
		select {
		case <-time.After(200 * time.Millisecond):
			lg.Info("外部服务返回成功")
			return nil
		case <-ctx.Done():
			lg.Warn("外部服务调用超时: %v", ctx.Err())
			return ctx.Err()
		}
	}, scheduler.WithTimeout(50*time.Millisecond)); err != nil {
		lg.Error("注册外部调用任务失败: %v", err)
	}

	// Ctrl+C 时优雅关闭：等待正在执行的任务结束
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
	fmt.Println("收到退出信号，等待任务执行完毕 ...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := sch.Shutdown(ctx); err != nil {
		lg.Error("调度器关闭超时: %v", err)
	}

	st := sch.Stats()
	lg.Info("调度器已停止：任务数=%d 触发=%d 失败=%d", st.Tasks, st.Runs, st.Failures)

}
