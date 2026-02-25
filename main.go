package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/timlinux/little-boxes/backend"
	"github.com/timlinux/little-boxes/frontend"
)

const (
	defaultPort = 8765
	version     = "1.0.0"
)

func main() {
	// Command-line flags
	serverMode := flag.Bool("server", false, "Run in server-only mode")
	clientMode := flag.Bool("client", false, "Run in client-only mode (connect to existing server)")
	webMode := flag.Bool("web", false, "Run server for web frontend only (no TUI)")
	port := flag.Int("port", defaultPort, "Port for the API server")
	host := flag.String("host", "localhost", "Host for the API server (client mode)")
	showVersion := flag.Bool("version", false, "Show version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Printf("Little Boxes v%s\n", version)
		os.Exit(0)
	}

	// Determine run mode
	switch {
	case *serverMode:
		runServerOnly(*port)
	case *clientMode:
		runClientOnly(*host, *port)
	case *webMode:
		runWebServer(*port)
	default:
		runCombined(*port)
	}
}

// runServerOnly runs only the HTTP server
func runServerOnly(port int) {
	fmt.Printf("Starting Little Boxes server on port %d...\n", port)

	// Create PID file
	pidFile := getPIDFilePath()
	if err := writePIDFile(pidFile); err != nil {
		log.Printf("Warning: Could not write PID file: %v", err)
	}
	defer os.Remove(pidFile)

	// Create and start server
	server := backend.NewServer(port)

	// Handle shutdown signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		fmt.Println("\nShutting down server...")
		server.Stop()
	}()

	// Start server (blocking)
	if err := server.Start(); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}

// runClientOnly runs only the TUI client
func runClientOnly(host string, port int) {
	fmt.Println("Connecting to server...")

	baseURL := fmt.Sprintf("http://%s:%d", host, port)
	client := frontend.NewClient(baseURL)

	// Wait for server to be available
	if err := client.WaitForServer(5 * time.Second); err != nil {
		log.Fatalf("Could not connect to server: %v", err)
	}

	// Create session
	if err := client.CreateSession(backend.DefaultConfig()); err != nil {
		log.Fatalf("Could not create session: %v", err)
	}
	defer client.DeleteSession()

	// Run TUI
	runTUI(client, nil)
}

// runWebServer runs the server for web frontend only
func runWebServer(port int) {
	fmt.Printf("Starting Little Boxes web server on port %d...\n", port)
	fmt.Printf("Open http://localhost:%d in your browser\n", port)
	fmt.Println("Press Ctrl+C to stop")

	server := backend.NewServer(port)

	// Handle shutdown signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		fmt.Println("\nShutting down server...")
		server.Stop()
	}()

	if err := server.Start(); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}

// runCombined runs both server and TUI client
func runCombined(port int) {
	// Start server in background
	server := backend.NewServer(port)
	server.StartAsync()

	// Wait for server to be ready
	if err := server.WaitForReady(5 * time.Second); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}

	// Create client and session
	baseURL := fmt.Sprintf("http://localhost:%d", port)
	client := frontend.NewClient(baseURL)

	if err := client.CreateSession(backend.DefaultConfig()); err != nil {
		log.Fatalf("Could not create session: %v", err)
	}

	// Run TUI (cleanup happens after)
	runTUI(client, server)

	// Cleanup
	client.DeleteSession()
	server.Stop()
}

// runTUI runs the terminal UI using tcell and Physix-go physics
func runTUI(client *frontend.Client, server *backend.Server) {
	// Create local engine for physics-based gameplay
	var engine *backend.Engine
	if server != nil {
		engine = backend.NewEngine(backend.DefaultConfig())
		engine.LoadStats()
	}

	// Create tcell-based UI with physics
	ui, err := frontend.NewTcellUI(client, engine)
	if err != nil {
		log.Fatalf("Failed to create UI: %v", err)
	}
	defer ui.Close()

	// Run the UI
	if err := ui.Run(); err != nil {
		log.Fatalf("Error running UI: %v", err)
	}

	// Save stats on exit
	if engine != nil {
		engine.SaveStats()
	} else if client != nil {
		client.SaveStats()
	}
}

// getPIDFilePath returns the path for the PID file
func getPIDFilePath() string {
	runtimeDir := os.Getenv("XDG_RUNTIME_DIR")
	if runtimeDir == "" {
		runtimeDir = os.TempDir()
	}
	return filepath.Join(runtimeDir, "little-boxes.pid")
}

// writePIDFile writes the current PID to a file
func writePIDFile(path string) error {
	return os.WriteFile(path, []byte(fmt.Sprintf("%d", os.Getpid())), 0644)
}
