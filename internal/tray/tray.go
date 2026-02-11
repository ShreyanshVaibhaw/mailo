package tray

import (
	"fmt"

	"github.com/getlantern/systray"
)

// Tray manages the system tray icon and menu.
type Tray struct {
	onShow    func()
	onSync    func()
	onQuit    func()
	mUnread   *systray.MenuItem
	ready     chan struct{}
}

// New creates a new tray manager.
func New(onShow, onSync, onQuit func()) *Tray {
	return &Tray{
		onShow: onShow,
		onSync: onSync,
		onQuit: onQuit,
		ready:  make(chan struct{}),
	}
}

// Run starts the system tray. Blocks until quit.
func (t *Tray) Run() {
	systray.Run(t.onReady, t.onExit)
}

// Quit cleanly exits the system tray.
func (t *Tray) Quit() {
	systray.Quit()
}

func (t *Tray) onReady() {
	systray.SetTitle("Mailo")
	systray.SetTooltip("Mailo — Privacy-first mail")

	t.mUnread = systray.AddMenuItem("No unread mail", "Unread count")
	t.mUnread.Disable()
	systray.AddSeparator()
	mShow := systray.AddMenuItem("Open Mailo", "Show window")
	mSync := systray.AddMenuItem("Sync Now", "Sync all accounts")
	systray.AddSeparator()
	mQuit := systray.AddMenuItem("Quit", "Exit Mailo")

	close(t.ready)

	go func() {
		for {
			select {
			case <-mShow.ClickedCh:
				if t.onShow != nil {
					t.onShow()
				}
			case <-mSync.ClickedCh:
				if t.onSync != nil {
					t.onSync()
				}
			case <-mQuit.ClickedCh:
				if t.onQuit != nil {
					t.onQuit()
				}
				systray.Quit()
				return
			}
		}
	}()
}

func (t *Tray) onExit() {}

// SetUnreadCount updates the tray tooltip and unread menu item.
func (t *Tray) SetUnreadCount(count int) {
	select {
	case <-t.ready:
	default:
		return
	}
	if count > 0 {
		systray.SetTooltip(fmt.Sprintf("Mailo — %d unread", count))
		t.mUnread.SetTitle(fmt.Sprintf("%d unread messages", count))
	} else {
		systray.SetTooltip("Mailo — No unread mail")
		t.mUnread.SetTitle("No unread mail")
	}
}
