package services

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadIPFSConfig(t *testing.T) {
	repo := t.TempDir()
	config := `{"Addresses":{"API":"/ip4/127.0.0.1/tcp/5001"}}`
	if err := os.WriteFile(filepath.Join(repo, "config"), []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := readIPFSConfig(repo)
	if err != nil {
		t.Fatalf("readIPFSConfig: %v", err)
	}
	if got != "/ip4/127.0.0.1/tcp/5001" {
		t.Errorf("readIPFSConfig = %q, want /ip4/127.0.0.1/tcp/5001", got)
	}
}

func TestIpfsRepoPath(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	tests := []struct {
		name       string
		configured string
		envPath    string
		want       string
	}{
		{"configured wins", "/from/config", "/from/env", "/from/config"},
		{"IPFS_PATH when not configured", "", "/from/env", "/from/env"},
		{"home when neither", "", "", filepath.Join(home, ".ipfs")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("IPFS_PATH", tt.envPath)
			got, err := ipfsRepoPath(tt.configured)
			if err != nil {
				t.Fatalf("ipfsRepoPath: %v", err)
			}
			if got != tt.want {
				t.Errorf("ipfsRepoPath(%q) = %q, want %q", tt.configured, got, tt.want)
			}
		})
	}
}
