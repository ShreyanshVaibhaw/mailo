package mail

import (
	"crypto/tls"
	"fmt"
	"sync"
	"time"

	imapclient "github.com/emersion/go-imap/v2/imapclient"
)

// PoolConfig holds connection pool settings.
type PoolConfig struct {
	MaxConns    int
	IdleTimeout time.Duration
}

// DefaultPoolConfig returns sensible defaults for low memory usage.
func DefaultPoolConfig() *PoolConfig {
	return &PoolConfig{
		MaxConns:    2,
		IdleTimeout: 5 * time.Minute,
	}
}

// poolEntry tracks a single IMAP connection.
type poolEntry struct {
	client    *imapclient.Client
	lastUsed  time.Time
	inUse     bool
}

// Pool manages a pool of IMAP connections per account.
type Pool struct {
	mu      sync.Mutex
	pools   map[string][]*poolEntry // accountID -> connections
	config  *PoolConfig
	closeCh chan struct{}
}

// NewPool creates a connection pool.
func NewPool(cfg *PoolConfig) *Pool {
	if cfg == nil {
		cfg = DefaultPoolConfig()
	}
	p := &Pool{
		pools:   make(map[string][]*poolEntry),
		config:  cfg,
		closeCh: make(chan struct{}),
	}
	go p.reaper()
	return p
}

// Get returns an IMAP client for the given account, creating one if needed.
func (p *Pool) Get(accountID, host string, port int, username, password string) (*imapclient.Client, error) {
	p.mu.Lock()

	// Look for an idle connection
	entries := p.pools[accountID]
	for _, e := range entries {
		if !e.inUse {
			e.inUse = true
			e.lastUsed = time.Now()
			p.mu.Unlock()

			// Verify connection is still alive with a NOOP
			if err := e.client.Noop().Wait(); err != nil {
				// Connection is dead, remove it
				p.remove(accountID, e)
				break
			}
			return e.client, nil
		}
	}
	p.mu.Unlock()

	// Create new connection
	client, err := p.dial(host, port, username, password)
	if err != nil {
		return nil, err
	}

	entry := &poolEntry{
		client:   client,
		lastUsed: time.Now(),
		inUse:    true,
	}

	p.mu.Lock()
	p.pools[accountID] = append(p.pools[accountID], entry)
	p.mu.Unlock()

	return client, nil
}

// Put returns a connection to the pool.
func (p *Pool) Put(accountID string, client *imapclient.Client) {
	p.mu.Lock()
	defer p.mu.Unlock()

	entries := p.pools[accountID]
	for _, e := range entries {
		if e.client == client {
			e.inUse = false
			e.lastUsed = time.Now()
			return
		}
	}
}

// Remove removes a specific connection from the pool.
func (p *Pool) remove(accountID string, entry *poolEntry) {
	p.mu.Lock()
	defer p.mu.Unlock()

	entries := p.pools[accountID]
	for i, e := range entries {
		if e == entry {
			entry.client.Close()
			p.pools[accountID] = append(entries[:i], entries[i+1:]...)
			return
		}
	}
}

// CloseAccount closes all connections for an account.
func (p *Pool) CloseAccount(accountID string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	for _, e := range p.pools[accountID] {
		e.client.Close()
	}
	delete(p.pools, accountID)
}

// Close shuts down the pool and closes all connections.
func (p *Pool) Close() {
	close(p.closeCh)

	p.mu.Lock()
	defer p.mu.Unlock()

	for id, entries := range p.pools {
		for _, e := range entries {
			e.client.Close()
		}
		delete(p.pools, id)
	}
}

// dial creates a new IMAP connection.
func (p *Pool) dial(host string, port int, username, password string) (*imapclient.Client, error) {
	addr := fmt.Sprintf("%s:%d", host, port)

	var client *imapclient.Client
	var err error

	if port == 993 {
		// Implicit TLS
		tlsConfig := &tls.Config{ServerName: host}
		client, err = imapclient.DialTLS(addr, &imapclient.Options{
			TLSConfig: tlsConfig,
		})
	} else {
		// STARTTLS
		tlsConfig := &tls.Config{ServerName: host}
		client, err = imapclient.DialStartTLS(addr, &imapclient.Options{
			TLSConfig: tlsConfig,
		})
	}
	if err != nil {
		return nil, fmt.Errorf("dialing %s: %w", addr, err)
	}

	// Authenticate
	if err := client.Login(username, password).Wait(); err != nil {
		client.Close()
		return nil, fmt.Errorf("login failed: %w", err)
	}

	return client, nil
}

// reaper periodically closes idle connections.
func (p *Pool) reaper() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-p.closeCh:
			return
		case <-ticker.C:
			p.mu.Lock()
			now := time.Now()
			for id, entries := range p.pools {
				var active []*poolEntry
				for _, e := range entries {
					if !e.inUse && now.Sub(e.lastUsed) > p.config.IdleTimeout {
						e.client.Close()
					} else {
						active = append(active, e)
					}
				}
				p.pools[id] = active
			}
			p.mu.Unlock()
		}
	}
}
