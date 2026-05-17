package main

import (
	"context"
	"errors"
	"os"
	"sync"
	"syscall"
	"testing"
	"time"
)

type shutdownRecorder struct {
	mu        sync.Mutex
	called    bool
	ctx       context.Context
	ctxErr    error
	deadline  time.Time
	hasDL     bool
	returnErr error
}

func (s *shutdownRecorder) Shutdown(ctx context.Context) error {
	s.mu.Lock()
	s.called = true
	s.ctx = ctx
	s.ctxErr = ctx.Err()
	s.deadline, s.hasDL = ctx.Deadline()
	err := s.returnErr
	s.mu.Unlock()
	return err
}

func TestGracefulShutdownUsesFreshTimeoutContext(t *testing.T) {
	t.Parallel()

	srv := &shutdownRecorder{}
	timeout := 250 * time.Millisecond

	if err := gracefulShutdown(srv, timeout); err != nil {
		t.Fatalf("gracefulShutdown error: %v", err)
	}

	srv.mu.Lock()
	defer srv.mu.Unlock()
	if !srv.called {
		t.Fatal("expected shutdown to be called")
	}
	if srv.ctx == nil {
		t.Fatal("expected shutdown context to be set")
	}
	if err := srv.ctxErr; err != nil {
		t.Fatalf("expected non-canceled context passed to Shutdown, got: %v", err)
	}
	if !srv.hasDL {
		t.Fatal("expected shutdown context deadline")
	}
	if !srv.deadline.After(time.Now()) {
		t.Fatalf("expected future deadline, got: %v", srv.deadline)
	}
}

func TestGracefulShutdownIgnoresContextCanceled(t *testing.T) {
	t.Parallel()

	srv := &shutdownRecorder{returnErr: context.Canceled}
	if err := gracefulShutdown(srv, 100*time.Millisecond); err != nil {
		t.Fatalf("expected nil error for context.Canceled, got: %v", err)
	}
}

func TestGracefulShutdownReturnsUnexpectedError(t *testing.T) {
	t.Parallel()

	wantErr := errors.New("boom")
	srv := &shutdownRecorder{returnErr: wantErr}
	if err := gracefulShutdown(srv, 100*time.Millisecond); !errors.Is(err, wantErr) {
		t.Fatalf("expected propagated error %v, got: %v", wantErr, err)
	}
}

func TestArmForceExitOnSignalExits(t *testing.T) {
	t.Parallel()

	sigCh := make(chan os.Signal, 1)
	exitCalled := make(chan int, 1)

	stop := armForceExitOnSignal(sigCh, func(code int) {
		exitCalled <- code
	}, nil)
	defer stop()

	sigCh <- syscall.SIGINT

	select {
	case code := <-exitCalled:
		if code != 1 {
			t.Fatalf("expected exit code 1, got %d", code)
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatal("expected forced exit on second signal")
	}
}

func TestDrainSignalDropsSinglePendingSignal(t *testing.T) {
	t.Parallel()

	sigCh := make(chan os.Signal, 2)
	sigCh <- syscall.SIGINT

	drainSignal(sigCh)

	select {
	case <-sigCh:
		t.Fatal("expected queued signal to be drained")
	default:
	}
}
