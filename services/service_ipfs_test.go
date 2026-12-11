package services

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadIPFSConfigHonorsIpfsPath(t *testing.T) {
	repo := t.TempDir()
	config := `{"Addresses":{"API":"/ip4/127.0.0.1/tcp/5001"}}`
	if err := os.WriteFile(filepath.Join(repo, "config"), []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("IPFS_PATH", repo)

	got, err := readIPFSConfig()
	if err != nil {
		t.Fatalf("readIPFSConfig: %v", err)
	}
	if got != "/ip4/127.0.0.1/tcp/5001" {
		t.Errorf("readIPFSConfig = %q, want /ip4/127.0.0.1/tcp/5001", got)
	}
}

func TestIpfsRepoPathDefaultsToHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("IPFS_PATH", "")

	got, err := ipfsRepoPath()
	if err != nil {
		t.Fatalf("ipfsRepoPath: %v", err)
	}
	if want := filepath.Join(home, ".ipfs"); got != want {
		t.Errorf("ipfsRepoPath = %q, want %q", got, want)
	}
}
