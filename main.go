package main

import (
	"context"
	"embed"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"

	"github.com/user/mailo/internal/config"
	"github.com/user/mailo/internal/crypto"
	"github.com/user/mailo/internal/mail"
	"github.com/user/mailo/internal/server"
	"github.com/user/mailo/internal/store"
)

//go:embed ui/*
var uiAssets embed.FS

func main() {
	log.SetFlags(log.Ltime | log.Lshortfile)

	// Load config
	cfg, err := config.Load()
	if err != nil {
		log.Printf("Warning: using default config: %v", err)
		cfg = config.DefaultConfig()
	}

	// Open database
	dataDir, err := config.DataDir()
	if err != nil {
		log.Fatalf("Failed to determine data directory: %v", err)
	}

	db, err := store.Open(dataDir)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	// Initialize crypto
	vault := crypto.NewVault()
	keyring := crypto.NewKeyring(vault)

	// Initialize mail
	pool := mail.NewPool(mail.DefaultPoolConfig())
	defer pool.Close()

	imapClient := mail.NewIMAPClient(pool, db)
	smtpClient := mail.NewSMTPClient()

	// Build the app
	app := &server.App{
		DB:       db,
		Vault:    vault,
		Keyring:  keyring,
		Config:   cfg,
		IMAP:     imapClient,
		SMTP:     smtpClient,
		Pool:     pool,
		UIAssets: uiAssets,
	}

	// Find available port
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatalf("Failed to bind port: %v", err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	listener.Close()

	addr := fmt.Sprintf("127.0.0.1:%d", port)
	url := fmt.Sprintf("http://%s", addr)

	// Create HTTP server
	router := server.NewRouter(app)
	srv := &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// Start HTTP server
	go func() {
		log.Printf("Starting server on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// Give the server a moment to start
	time.Sleep(100 * time.Millisecond)

	// Check if we should use webview or just serve
	if os.Getenv("MAILO_HEADLESS") == "1" {
		log.Printf("Headless mode: open %s in your browser", url)
		// Wait for signal
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
	} else {
		// Try to open with webview, fall back to browser
		if err := openWebView(url); err != nil {
			log.Printf("WebView not available, opening browser: %v", err)
			openBrowser(url)

			// Wait for signal
			sigCh := make(chan os.Signal, 1)
			signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
			<-sigCh
		}
	}

	// Graceful shutdown
	log.Println("Shutting down...")
	vault.Lock()
	keyring.Clear()
	pool.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	srv.Shutdown(ctx)
}

// openWebView tries to open a WebView2 window.
// Returns an error if WebView2 is not available.
func openWebView(url string) error {
	// WebView2 integration — using system browser as fallback.
	// For full native window, build with webview_go tag:
	//   go build -tags webview
	// Otherwise, falls back to system browser.
	return fmt.Errorf("webview not compiled (build with -tags webview for native window)")
}

// openBrowser opens the default system browser.
func openBrowser(url string) {
	cmd := exec.Command("cmd", "/c", "start", url)
	cmd.Start()
}
