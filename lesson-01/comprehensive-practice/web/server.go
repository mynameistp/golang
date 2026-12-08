package web

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"
)

type Server struct {
	// Addr 是监听地址，例如 ":8080"。
	Addr string
	// Handler 是处理所有请求的 http.Handler。
	Handler http.Handler
	// Logger 用于打印启动与关闭日志，为 nil 时用标准 logger。
	Logger *log.Logger
	// ReadTimeout / WriteTimeout / IdleTimeout 为 0 时使用下面的默认值。
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration

	ShutdownTimeout time.Duration
}

const (
	defaultReadTimeout  = 10 * time.Second
	defaultWriteTimeout = 15 * time.Second
	defaultIdleTimeout  = 60 * time.Second
	defaultShutdownTime = 5 * time.Second
)

func (s *Server) Run(ctx context.Context) error {
	logger := s.logger()

	srv := &http.Server{
		Addr:         s.Addr,
		Handler:      s.Handler,
		ReadTimeout:  s.orDefault(s.ReadTimeout, defaultReadTimeout),
		WriteTimeout: s.orDefault(s.WriteTimeout, defaultWriteTimeout),
		IdleTimeout:  s.orDefault(s.IdleTimeout, defaultIdleTimeout),
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Printf("HTTP 服务器启动: %s", s.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
			return
		}
		errCh <- nil
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		logger.Println("收到退出信号，开始优雅关闭…")
		timeout := s.ShutdownTimeout
		if timeout <= 0 {
			timeout = defaultShutdownTime
		}
		shutdownCtx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			return err
		}
		logger.Println("服务器已安全退出")
		return nil
	}

}

// orDefault 在值为 0 时返回默认值。
func (s *Server) orDefault(v, def time.Duration) time.Duration {
	if v <= 0 {
		return def
	}
	return v
}

// logger 返回可用的日志器。
func (s *Server) logger() *log.Logger {
	if s.Logger != nil {
		return s.Logger
	}
	return log.Default()
}
