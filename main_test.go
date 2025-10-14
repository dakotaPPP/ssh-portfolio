package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEnsureHostKey(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		setupPath func() string
		wantErr   bool
	}{
		{
			name: "create new host key",
			setupPath: func() string {
				dir := t.TempDir()
				return filepath.Join(dir, "test_host_key")
			},
			wantErr: false,
		},
		{
			name: "existing host key with secure permissions",
			setupPath: func() string {
				dir := t.TempDir()
				keyPath := filepath.Join(dir, "existing_key")
				
				// Create a dummy file with secure permissions
				if err := os.WriteFile(keyPath, []byte("dummy key"), 0600); err != nil {
					t.Fatalf("Failed to create test file: %v", err)
				}
				
				return keyPath
			},
			wantErr: false,
		},
		{
			name: "existing host key with insecure permissions",
			setupPath: func() string {
				dir := t.TempDir()
				keyPath := filepath.Join(dir, "insecure_key")
				
				// Create a dummy file with insecure permissions
				if err := os.WriteFile(keyPath, []byte("dummy key"), 0644); err != nil {
					t.Fatalf("Failed to create test file: %v", err)
				}
				
				return keyPath
			},
			wantErr: false, // Should not error, just warn
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			
			keyPath := tt.setupPath()
			
			err := ensureHostKey(keyPath)
			
			if tt.wantErr && err == nil {
				t.Error("Expected error but got none")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
			
			// Verify the file exists
			if _, err := os.Stat(keyPath); err != nil {
				t.Errorf("Host key file was not created: %v", err)
			}
		})
	}
}

func TestEnsureHostKeyPermissions(t *testing.T) {
	t.Parallel()
	
	dir := t.TempDir()
	keyPath := filepath.Join(dir, "permission_test_key")
	
	err := ensureHostKey(keyPath)
	if err != nil {
		t.Fatalf("Failed to create host key: %v", err)
	}
	
	// Check file permissions
	info, err := os.Stat(keyPath)
	if err != nil {
		t.Fatalf("Failed to stat host key file: %v", err)
	}
	
	// File should have 0600 permissions (owner read/write only)
	expectedMode := os.FileMode(0600)
	if info.Mode() != expectedMode {
		t.Errorf("Expected permissions %o, got %o", expectedMode, info.Mode())
	}
}

func TestEnsureHostKeyDirectoryCreation(t *testing.T) {
	t.Parallel()
	
	dir := t.TempDir()
	keyPath := filepath.Join(dir, "subdir", "nested", "host_key")
	
	err := ensureHostKey(keyPath)
	if err != nil {
		t.Fatalf("Failed to create host key in nested directory: %v", err)
	}
	
	// Verify the file exists
	if _, err := os.Stat(keyPath); err != nil {
		t.Errorf("Host key file was not created in nested directory: %v", err)
	}
	
	// Verify directory permissions
	dirInfo, err := os.Stat(filepath.Dir(keyPath))
	if err != nil {
		t.Fatalf("Failed to stat directory: %v", err)
	}
	
	// Directory should have 0700 permissions
	expectedDirMode := os.FileMode(0700)
	if dirInfo.Mode()&0777 != expectedDirMode {
		t.Errorf("Expected directory permissions %o, got %o", expectedDirMode, dirInfo.Mode()&0777)
	}
}
