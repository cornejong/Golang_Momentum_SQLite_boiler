package certs

import (
	"context"
	"fmt"
	"sync"
)

type DomainPolicy struct {
	mu      sync.RWMutex
	allowed map[string]struct{}
}

func NewDomainPolicy(hosts ...string) *DomainPolicy {
	policy := &DomainPolicy{allowed: make(map[string]struct{})}
	for _, host := range hosts {
		policy.allowed[host] = struct{}{}
	}

	return policy
}

func (p *DomainPolicy) HasDomains() bool {
	return len(p.allowed) > 0
}

func (p *DomainPolicy) AllowHost(ctx context.Context, host string) error {
	p.mu.RLock()
	defer p.mu.RUnlock()
	if _, ok := p.allowed[host]; ok {
		return nil
	}

	return fmt.Errorf("[DomainPolicy] Host %q not configured in HostWhitelist", host)
}

func (p *DomainPolicy) Add(host string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.allowed[host] = struct{}{}
}

func (p *DomainPolicy) Remove(host string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.allowed, host)
}
