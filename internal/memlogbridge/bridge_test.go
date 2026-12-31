package memlogbridge

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestMemlogBridgeIntegration(t *testing.T) {
	exe := strings.TrimSpace(os.Getenv("MEMLOG_EXE"))
	if exe == "" {
		if p, err := exec.LookPath("memlog"); err == nil {
			exe = p
		}
	}
	if exe == "" {
		t.Skip("MEMLOG_EXE is not set and memlog is not on PATH")
	}
	if _, err := os.Stat(exe); err != nil {
		t.Skipf("memlog executable not found at %s: %v", exe, err)
	}

	tmpHome := t.TempDir()
	t.Setenv("USERPROFILE", tmpHome)
	t.Setenv("HOME", tmpHome)
	dataDir := filepath.ToSlash(filepath.Join(tmpHome, "memlog-data"))

	cfg := ProviderConfig{
		Name:        "memlog",
		Type:        "memlog",
		ExePath:     exe,
		DataDir:     dataDir,
		ProfilePath: filepath.Join(filepath.FromSlash(dataDir), "l0", "global.md"),
	}
	if err := SaveConfig(cfg); err != nil {
		t.Fatalf("SaveConfig failed: %v", err)
	}

	ctx := context.Background()
	if _, err := runCmd(ctx, exe, "init", "--data-dir", dataDir); err != nil {
		t.Fatalf("memlog init failed: %v", err)
	}

	if err := SaveProfile(ctx, "# Global Memory\n\n- Prefer Go integration tests.\n"); err != nil {
		t.Fatalf("SaveProfile failed: %v", err)
	}

	if _, err := Record(ctx, "LayerFS uses InstaBox eva as default build box", "decision", "D:/repo/layerfs"); err != nil {
		t.Fatalf("Record failed: %v", err)
	}

	if _, err := Sync(ctx); err != nil {
		t.Fatalf("Sync failed: %v", err)
	}

	ov, err := GetOverview(ctx)
	if err != nil {
		t.Fatalf("GetOverview failed: %v", err)
	}
	if !ov.Healthy {
		t.Fatalf("expected healthy overview, got notices=%v", ov.Notices)
	}
	if !strings.Contains(ov.ProfileText, "Prefer Go integration tests.") {
		t.Fatalf("expected saved profile text, got %q", ov.ProfileText)
	}

	sr, err := Search(ctx, "LayerFS InstaBox", 5)
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}
	if len(sr.Hits) == 0 {
		t.Fatalf("expected non-empty search hits, meta=%s", sr.Meta)
	}
	hit := sr.Hits[0]
	if !strings.Contains(hit.Content, "InstaBox") {
		t.Fatalf("unexpected top hit content: %q", hit.Content)
	}
	hasDecisionBadge := false
	for _, b := range hit.Badges {
		if b == "decision" {
			hasDecisionBadge = true
		}
	}
	if !hasDecisionBadge {
		t.Fatalf("expected decision badge in hit badges, got %v", hit.Badges)
	}

	if _, err := Retract(ctx, hit.ID, "cleanup test"); err != nil {
		t.Fatalf("Retract failed: %v", err)
	}

	srAfter, err := Search(ctx, "LayerFS InstaBox", 5)
	if err != nil {
		t.Fatalf("Search after retract failed: %v", err)
	}
	for _, h := range srAfter.Hits {
		if h.ID == hit.ID {
			t.Fatalf("retracted event %s should not appear in search hits", hit.ID)
		}
	}
}
