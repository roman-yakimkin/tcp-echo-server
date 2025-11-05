package server

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"sync"
	"time"

	"tcp-echo-server/config"
)

type Server struct {
	cfg      *config.Config
	log      *log.Logger
	listener net.Listener
}

func NewServer(cfg *config.Config, log *log.Logger) *Server {
	return &Server{
		cfg: cfg,
		log: log,
	}
}

func (s *Server) Serve(ctx context.Context) error {
	listener, err := net.Listen("tcp", s.cfg.Addr)
	if err != nil {
		return fmt.Errorf("listener create error: %w", err)
	}
	s.listener = listener
	s.log.Printf("Сервер запущен на %s", s.cfg.Addr)
	defer func() {
		_ = listener.Close()
	}()

	errCh := make(chan error, 1)
	wg := sync.WaitGroup{}

	go func() {
		defer close(errCh)

		for {
			select {
			case <-ctx.Done():
				return
			default:
				conn, err := s.listener.Accept()

				// Ошибка из-за закрытия listener
				if err != nil {
					errCh <- fmt.Errorf("accept failed: %w", err)
					return
				}

				// Обработка соединения
				wg.Add(1)
				s.handleConn(ctx, conn, &wg)
			}
		}
	}()

	// Ждем или отмены контекста, или ошибки в Accept
	select {
	case <-errCh:
		if err != nil {
			return err
		}
	case <-ctx.Done():
		s.log.Println("Получена команда на завершение - останавливаем сервер ...")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), s.cfg.ReadDeadline*time.Second)
	defer cancel()

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		s.log.Println("Все соединения корректно завершены")
	case <-shutdownCtx.Done():
		s.log.Println("Таймаут при завершении соединений - принудительное завершение")
	}

	return nil
}

func (s *Server) handleConn(ctx context.Context, conn net.Conn, wg *sync.WaitGroup) {
	defer wg.Done()
	defer conn.Close()

	buf := make([]byte, 1024)

	select {
	case <-ctx.Done():
		return
	default:
		_ = conn.SetReadDeadline(time.Now().Add(s.cfg.ReadDeadline * time.Second))

		n, err := conn.Read(buf)
		if err != nil {
			var netErr net.Error
			ok := errors.As(err, &netErr)
			if ok && netErr.Timeout() {
				s.log.Println("Таймаут чтения от клиента")
			} else if err != io.EOF {
				s.log.Println("Ошибка чтения: %v", err)
			}

			return
		}

		// Отправлем те же данные обратно
		_, err = conn.Write(buf[:n])
		if err != nil {
			s.log.Println("Ошибка записи: %v", err)
		}
	}

}
