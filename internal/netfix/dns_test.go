package netfix

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseResolvConf(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "resolv.conf")
	content := "# Termux DNS\nnameserver 192.168.1.1\nnameserver 8.8.8.8\nnameserver not-an-ip\n"
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatalf("write resolv.conf: %v", err)
	}

	got := parseResolvConf(p)
	if len(got) != 2 || got[0] != "192.168.1.1:53" || got[1] != "8.8.8.8:53" {
		t.Fatalf("unexpected parsed nameservers: %v", got)
	}
}
