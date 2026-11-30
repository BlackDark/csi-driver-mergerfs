package node

import (
	"sync/atomic"
	"time"
)

const capacityInterval = 30 * time.Second

type branchCapacity struct {
	size, avail int64
}

func measureBranch(path string, statfs func(string) (Usage, error)) *branchCapacity {
	u, err := statfs(path)
	if err != nil {
		return nil
	}
	return &branchCapacity{size: u.TotalBytes, avail: u.AvailableBytes}
}

// One goroutine per branch, apart from Collect: a hung branch must stall only itself.
func (s *Server) watchCapacity(p *pool) {
	for i, b := range p.branches {
		go s.watchBranch(p, &p.capacity[i], b.Path)
	}
}

func (s *Server) watchBranch(p *pool, slot *atomic.Pointer[branchCapacity], path string) {
	for {
		slot.Store(measureBranch(path, s.deps.Statfs))
		select {
		case <-p.lost:
			return
		case <-p.served:
			return
		case <-s.deps.Clock.After(capacityInterval):
		}
	}
}
