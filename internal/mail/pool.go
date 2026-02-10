package mail

import (
	"sync"
	"time"

	"github.com/emersion/go-imap/v2/imapclient"
)

// Pool manages a pool of IMAP connections.
// Max 1 connection per account, 5 total, 5-minute idle timeout.
type Pool struct {
	mu       sync.Mutex
	conns    map[string]*poolEntry
	maxIdle  time.Duration
	maxTotal int
	done     chan struct{}
}

type poolEntry struct {
	client   *imapclient.Client
	lastUsed time.Time
}

func NewPool() *Pool {
	p := &Pool{
		conns:    make(map[string]*poolEntry),
		maxIdle:  5 * time.Minute,
		maxTotal: 5,
		done:     make(chan struct{}),
	}
	go p.reaper()
	return p
}

// Get returns the pooled IMAP client for the given account, or nil if none exists.
func (p *Pool) Get(accountID string) *imapclient.Client {
	p.mu.Lock()
	defer p.mu.Unlock()

	entry, ok := p.conns[accountID]
	if !ok {
		return nil
	}
	entry.lastUsed = time.Now()
	return entry.client
}

// Put stores an IMAP client in the pool. If the pool is at capacity and
// this account has no existing connection, the client is closed immediately.
func (p *Pool) Put(accountID string, client *imapclient.Client) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if _, exists := p.conns[accountID]; !exists && len(p.conns) >= p.maxTotal {
		client.Close()
		return
	}

	p.conns[accountID] = &poolEntry{
		client:   client,
		lastUsed: time.Now(),
	}
}

// Remove closes and removes the connection for the given account.
func (p *Pool) Remove(accountID string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if entry, ok := p.conns[accountID]; ok {
		entry.client.Close()
		delete(p.conns, accountID)
	}
}

// CloseAll closes all pooled connections and stops the idle reaper.
func (p *Pool) CloseAll() {
	select {
	case <-p.done:
		// already closed
	default:
		close(p.done)
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	for id, entry := range p.conns {
		entry.client.Close()
		delete(p.conns, id)
	}
}

// reaper periodically closes idle connections.
func (p *Pool) reaper() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			p.mu.Lock()
			now := time.Now()
			for id, entry := range p.conns {
				if now.Sub(entry.lastUsed) > p.maxIdle {
					entry.client.Close()
					delete(p.conns, id)
				}
			}
			p.mu.Unlock()
		case <-p.done:
			return
		}
	}
}
