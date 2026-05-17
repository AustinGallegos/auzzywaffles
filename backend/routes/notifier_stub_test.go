package routes_test

import (
	"context"
	"sync"
)

type stubNotifier struct {
	mu   sync.Mutex
	subs map[string][]chan struct{}
}

func newStubNotifier() *stubNotifier {
	return &stubNotifier{subs: make(map[string][]chan struct{})}
}

func (s *stubNotifier) Subscribe(ctx context.Context, key string) <-chan struct{} {
	ch := make(chan struct{}, 1)

	s.mu.Lock()
	s.subs[key] = append(s.subs[key], ch)
	s.mu.Unlock()

	go func() {
		<-ctx.Done()
		s.mu.Lock()
		defer s.mu.Unlock()
		subs := s.subs[key]
		for i, c := range subs {
			if c == ch {
				subs = append(subs[:i], subs[i+1:]...)
				break
			}
		}
		if len(subs) == 0 {
			delete(s.subs, key)
		} else {
			s.subs[key] = subs
		}
		close(ch)
	}()

	return ch
}

func (s *stubNotifier) Notify(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, ch := range s.subs[key] {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
}
