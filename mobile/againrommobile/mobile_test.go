package againrommobile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMobileShellMissingAndRealAssets(t *testing.T) {
	tmp := t.TempDir()
	s := &mobileShell{}
	s.configure(filepath.Join(tmp, "empty_rom2"), filepath.Join(tmp, "saves"))
	if s.app != nil {
		t.Fatalf("expected nil app for empty assets dir")
	}
	if len(s.missing) != len(requiredFiles) {
		t.Fatalf("expected %d missing files, got %d", len(requiredFiles), len(s.missing))
	}

	realDir := filepath.Clean(filepath.Join("..", "..", "..", "game", "rom2"))
	if _, err := os.Stat(filepath.Join(realDir, "MAIN.RES")); err != nil {
		t.Skip("local rom2 assets not present")
	}
	s.configure(realDir, filepath.Join(tmp, "saves2"))
	if s.app == nil {
		t.Fatalf("expected real rom2 assets to load, status=%q missing=%v", s.status, s.missing)
	}
}
