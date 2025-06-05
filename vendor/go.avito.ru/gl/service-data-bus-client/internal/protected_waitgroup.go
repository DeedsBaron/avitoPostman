package internal

import "sync"

type ProtectedWaitGroup struct {
	sync.WaitGroup
	sync.RWMutex
}

func (p *ProtectedWaitGroup) Add(delta int) {
	p.RWMutex.Lock()
	p.WaitGroup.Add(delta)
	p.RWMutex.Unlock()
}

func (p *ProtectedWaitGroup) Wait() {
	p.RWMutex.RLock()
	p.WaitGroup.Wait()
	p.RWMutex.RUnlock()
}
