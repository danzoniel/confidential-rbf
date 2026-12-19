package store

import (
	"sync"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

type PoolMetadata struct {
	PoolAddress       common.Address
	StripeCustomerID  string
	RoyaltyShareBps   uint64    // e.g. 500 = 5% of captured revenue
	LastSettledAt     time.Time // Last time a cycle deposit occurred
	PendingGrossCents int64     // Real-time captured revenue in USD cents
}

type MemoryStore struct {
	mu     sync.RWMutex
	pools  map[common.Address]*PoolMetadata
	byCust map[string]common.Address
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		pools:  make(map[common.Address]*PoolMetadata),
		byCust: make(map[string]common.Address),
	}
}

func (s *MemoryStore) RegisterPool(meta *PoolMetadata) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pools[meta.PoolAddress] = meta
	s.byCust[meta.StripeCustomerID] = meta.PoolAddress
}

func (s *MemoryStore) GetPool(addr common.Address) (*PoolMetadata, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	m, ok := s.pools[addr]
	return m, ok
}

func (s *MemoryStore) GetPoolByCustomer(custID string) (*PoolMetadata, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	addr, ok := s.byCust[custID]
	if !ok {
		return nil, false
	}
	return s.pools[addr], true
}

func (s *MemoryStore) AddRevenue(custID string, cents int64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	addr, ok := s.byCust[custID]
	if !ok {
		return false
	}
	s.pools[addr].PendingGrossCents += cents
	return true
}

func (s *MemoryStore) AddRevenueForPool(addr common.Address, cents int64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	meta, ok := s.pools[addr]
	if !ok {
		meta = &PoolMetadata{
			PoolAddress:       addr,
			StripeCustomerID:  addr.Hex(),
			RoyaltyShareBps:   500,                                  // Default 5% royalty share
			LastSettledAt:     time.Now().Add(-31 * 24 * time.Hour), // Ready to settle immediately
			PendingGrossCents: 0,
		}
		s.pools[addr] = meta
		s.byCust[addr.Hex()] = addr
	}
	meta.PendingGrossCents += cents
	return true
}

func (s *MemoryStore) ResetCycle(addr common.Address) (int64, uint64, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	meta, ok := s.pools[addr]
	if !ok {
		return 0, 0, false
	}
	gross := meta.PendingGrossCents
	meta.PendingGrossCents = 0
	meta.LastSettledAt = time.Now()
	return gross, meta.RoyaltyShareBps, true
}

func (s *MemoryStore) ListPools() []*PoolMetadata {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*PoolMetadata, 0, len(s.pools))
	for _, m := range s.pools {
		list = append(list, m)
	}
	return list
}
