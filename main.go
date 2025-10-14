// Package main implements an SSH-based portfolio server using Bubble Tea for the terminal UI.
// The server provides an interactive terminal interface showcasing projects, resume, and contact information.
package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/ssh"
	"github.com/charmbracelet/wish"
	bm "github.com/charmbracelet/wish/bubbletea"
	"github.com/charmbracelet/wish/logging"
	"ssh-portfolio/internal/ui"
)

const (
	host = "0.0.0.0"
	port = "2222" // Use 2222 for local development, 22 for production
)

func main() {
	// Generate or load SSH host key
	hostKeyPath := "host_key"
	if err := ensureHostKey(hostKeyPath); err != nil {
		log.Fatalf("Failed to ensure host key: %v", err)
	}

	// Configure SSH server with security best practices
	s, err := wish.NewServer(
		wish.WithAddress(fmt.Sprintf("%s:%s", host, port)),
		wish.WithHostKeyPath(hostKeyPath),
		wish.WithMiddleware(
			bm.Middleware(bm.Handler(teaHandler)),
			logging.Middleware(),
		),
	)
	if err != nil {
		log.Fatalf("Failed to create SSH server: %v", err)
	}

	fmt.Printf("SSH Portfolio server starting on %s:%s\n", host, port)
	fmt.Println("Connect with: ssh localhost -p 2222")
	fmt.Println("Press Ctrl+C to stop the server")

	// Start the server with proper error handling
	if err := s.ListenAndServe(); err != nil {
		log.Fatalf("Failed to start SSH server: %v", err)
	}
}

// teaHandler creates a Bubble Tea program for each SSH session.
// It returns an error if the session doesn't have an active PTY.
func teaHandler(s ssh.Session) (tea.Model, []tea.ProgramOption) {
	// Get terminal dimensions
	pty, _, active := s.Pty()
	if !active {
		fmt.Fprintf(s, "Terminal is required\n")
		s.Exit(1)
		return nil, nil
	}

	// Create the root model
	model := ui.NewModel()

	// Configure program options
	opts := []tea.ProgramOption{
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	}

	// Set initial terminal size
	if pty.Window.Height > 0 && pty.Window.Width > 0 {
		opts = append(opts, tea.WithInput(s), tea.WithOutput(s))
	}

	return model, opts
}

// ensureHostKey generates a new SSH host key if it doesn't exist.
// It creates a 2048-bit RSA key with secure permissions (0600).
func ensureHostKey(path string) error {
	// Check if host key already exists
	if _, err := os.Stat(path); err == nil {
		// Verify file permissions are secure
		info, err := os.Stat(path)
		if err != nil {
			return fmt.Errorf("failed to stat existing host key: %w", err)
		}
		if info.Mode()&077 != 0 {
			log.Printf("Warning: Host key file %s has insecure permissions (%o)", path, info.Mode())
		}
		return nil
	}

	// Generate new RSA key with secure random source
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return fmt.Errorf("failed to generate RSA key: %w", err)
	}

	// Encode private key
	privateKeyPEM := &pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(key),
	}

	// Create directory if it doesn't exist with secure permissions
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// Write private key to file with secure permissions
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return fmt.Errorf("failed to create host key file: %w", err)
	}
	defer func() {
		if closeErr := file.Close(); closeErr != nil {
			log.Printf("Warning: Failed to close host key file: %v", closeErr)
		}
	}()

	if err := pem.Encode(file, privateKeyPEM); err != nil {
		return fmt.Errorf("failed to encode private key: %w", err)
	}

	fmt.Printf("Generated new SSH host key at %s\n", path)
	return nil
}
