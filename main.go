package main

import (
	"context"
	"embed"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	webview2 "github.com/jchv/go-webview2"

	"mailo/internal/crypto"
	"mailo/internal/mail"
	"mailo/internal/server"
	"mailo/internal/store"
)

//go:embed ui/*
var uiAssets embed.FS

func main() {
	log.SetFlags(log.Ltime | log.Lshortfile)

	// Open database at %APPDATA%/Mailo/vault.db
	dataDir := appDataDir()
	db, err := store.Open(dataDir)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	// Initialize crypto vault, keyring, and connection pool
	vault := crypto.NewVault()
	keyring := crypto.NewKeyring(vault)
	pool := mail.NewPool()

	// Wire encryption/decryption functions on the DB using the vault's DEK.
	// These functions are safe to set now — they retrieve the DEK on each call,
	// so they work correctly after vault unlock/lock cycles.
	db.Encrypt = func(data []byte) ([]byte, error) {
		if len(data) == 0 {
			return nil, nil
		}
		dek, err := vault.DEK()
		if err != nil {
			return nil, err
		}
		defer crypto.Wipe(dek)
		return crypto.Encrypt(data, dek)
	}
	db.Decrypt = func(data []byte) ([]byte, error) {
		if len(data) == 0 {
			return nil, nil
		}
		dek, err := vault.DEK()
		if err != nil {
			return nil, err
		}
		defer crypto.Wipe(dek)
		return crypto.Decrypt(data, dek)
	}

	// Build real-time components
	idle := mail.NewIdleManager()
	wsHub := server.NewWSHub()

	// Wire IDLE callback to broadcast via WebSocket
	idle.OnNew = func(accountID string) {
		wsHub.Broadcast(server.WSEvent{Type: "new_mail", Data: map[string]string{"account_id": accountID}})
	}

	// Build the app
	app := &server.App{
		DB:       db,
		Vault:    vault,
		Keyring:  keyring,
		Pool:     pool,
		Idle:     idle,
		WS:       wsHub,
		UIAssets: uiAssets,
		DataDir:  dataDir,
	}

	// Bind to a random available port on localhost
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatalf("Failed to bind port: %v", err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	url := fmt.Sprintf("http://%s", addr)

	// Create HTTP server
	router := server.NewRouter(app)
	srv := &http.Server{
		Handler:      router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// Start HTTP server on the listener
	go func() {
		log.Printf("Starting server on %s", addr)
		if err := srv.Serve(listener); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// Give the server a moment to start
	time.Sleep(50 * time.Millisecond)

	// Headless mode for testing
	if os.Getenv("MAILO_HEADLESS") == "1" {
		log.Printf("Headless mode: open %s in your browser", url)
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
	} else {
		// Create native WebView2 window
		w := webview2.New(false)
		if w == nil {
			log.Fatal("Failed to create WebView2 window (is WebView2 runtime installed?)")
		}
		defer w.Destroy()

		w.SetTitle("Mailo")
		w.SetSize(1200, 800, webview2.HintNone)
		w.Navigate(url)
		w.Run()
	}

	// Graceful shutdown
	log.Println("Shutting down...")
	idle.StopAll()
	pool.CloseAll()
	keyring.Clear()
	vault.Lock()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	srv.Shutdown(ctx)
}

// appDataDir returns %APPDATA%/Mailo, creating it if needed.
func appDataDir() string {
	appData := os.Getenv("APPDATA")
	if appData == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			log.Fatalf("Cannot determine home directory: %v", err)
		}
		appData = home + "\\AppData\\Roaming"
	}
	dir := appData + "\\Mailo"
	os.MkdirAll(dir, 0700)
	return dir
}
