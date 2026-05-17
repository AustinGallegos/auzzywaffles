package routes

import (
	"sync"
	"sync/atomic"
)

type DrainController struct {
	draining atomic.Bool
	done     chan struct{}
	once     sync.Once
}

func NewDrainController() *DrainController {
	return &DrainController{
		done: make(chan struct{}),
	}
}

func (d *DrainController) Start() {
	if d == nil {
		return
	}
	d.draining.Store(true)
	d.once.Do(func() {
		close(d.done)
	})
}

func (d *DrainController) IsDraining() bool {
	if d == nil {
		return false
	}
	return d.draining.Load()
}

func (d *DrainController) Done() <-chan struct{} {
	if d == nil {
		return nil
	}
	return d.done
}
