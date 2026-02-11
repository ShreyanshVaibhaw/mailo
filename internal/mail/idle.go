package mail

import (
	"log"
	"sync"
	"time"

	"github.com/emersion/go-imap/v2/imapclient"

	"mailo/internal/store"
)

// IdleManager manages IMAP IDLE connections for real-time sync.
type IdleManager struct {
	mu       sync.Mutex
	watchers map[string]*idleWatcher
	done     chan struct{}
	OnNew    func(accountID string) // callback when new mail arrives
}

type idleWatcher struct {
	accountID string
	client    *imapclient.Client
	stop      chan struct{}
}

func NewIdleManager() *IdleManager {
	return &IdleManager{
		watchers: make(map[string]*idleWatcher),
		done:     make(chan struct{}),
	}
}

// Watch starts an IMAP IDLE watcher for the given account.
func (m *IdleManager) Watch(accountID string, acct *store.Account, username, password string) {
	m.mu.Lock()
	if _, exists := m.watchers[accountID]; exists {
		m.mu.Unlock()
		return
	}
	m.mu.Unlock()

	go m.watchLoop(accountID, acct, username, password)
}

func (m *IdleManager) watchLoop(accountID string, acct *store.Account, username, password string) {
	stop := make(chan struct{})
	w := &idleWatcher{accountID: accountID, stop: stop}
	m.mu.Lock()
	m.watchers[accountID] = w
	m.mu.Unlock()

	defer func() {
		m.mu.Lock()
		delete(m.watchers, accountID)
		m.mu.Unlock()
	}()

	for {
		select {
		case <-m.done:
			return
		case <-stop:
			return
		default:
		}

		client, err := ConnectIMAP(acct.IMAPHost, acct.IMAPPort, username, password)
		if err != nil {
			log.Printf("IDLE connect error for %s: %v", accountID[:8], err)
			time.Sleep(30 * time.Second)
			continue
		}

		w.client = client

		// Select INBOX for IDLE
		if _, err := client.Select("INBOX", nil).Wait(); err != nil {
			log.Printf("IDLE select error for %s: %v", accountID[:8], err)
			client.Close()
			time.Sleep(30 * time.Second)
			continue
		}

		// Start IDLE with 20-minute timeout (RFC recommends <29 min)
		idleCmd, err := client.Idle()
		if err != nil {
			log.Printf("IDLE start error for %s: %v", accountID[:8], err)
			client.Close()
			time.Sleep(30 * time.Second)
			continue
		}

		// Wait for either: server notification, timeout, or stop signal
		timer := time.NewTimer(20 * time.Minute)
		idleDone := make(chan error, 1)

		go func() {
			idleDone <- idleCmd.Wait()
		}()

		select {
		case err := <-idleDone:
			timer.Stop()
			idleCmd.Close()
			client.Close()
			if err == nil {
				// Server sent unilateral data (new mail, etc.)
				if m.OnNew != nil {
					m.OnNew(accountID)
				}
			}
		case <-timer.C:
			// Refresh IDLE (reconnect loop)
			idleCmd.Close()
			client.Close()
		case <-stop:
			timer.Stop()
			idleCmd.Close()
			client.Close()
			return
		case <-m.done:
			timer.Stop()
			idleCmd.Close()
			client.Close()
			return
		}
	}
}

// Unwatch stops the IDLE watcher for the given account.
func (m *IdleManager) Unwatch(accountID string) {
	m.mu.Lock()
	if w, ok := m.watchers[accountID]; ok {
		close(w.stop)
		delete(m.watchers, accountID)
	}
	m.mu.Unlock()
}

// StopAll stops all IDLE watchers.
func (m *IdleManager) StopAll() {
	select {
	case <-m.done:
	default:
		close(m.done)
	}

	m.mu.Lock()
	for id, w := range m.watchers {
		select {
		case <-w.stop:
		default:
			close(w.stop)
		}
		if w.client != nil {
			w.client.Close()
		}
		delete(m.watchers, id)
	}
	m.mu.Unlock()
}
