package store

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNewStore_SnapshotsExistingStateAndKeepsData(t *testing.T) {
	dir := t.TempDir()
	s, err := NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	if _, _, err := s.CreateFolder("Keep Me"); err != nil {
		t.Fatalf("CreateFolder: %v", err)
	}

	// Simulate a redeploy: a new process opens the same data dir.
	s2, err := NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore (restart): %v", err)
	}
	found := false
	for _, f := range s2.GetState().Folders {
		if f == "Keep Me" {
			found = true
		}
	}
	if !found {
		t.Fatalf("folder lost across restart: %v", s2.GetState().Folders)
	}

	snaps, _ := filepath.Glob(filepath.Join(dir, SnapshotsDir, "state-*.json"))
	if len(snaps) == 0 {
		t.Fatalf("expected a startup snapshot in %s", SnapshotsDir)
	}
}

func TestNewStore_RefusesToStartOnCorruptState(t *testing.T) {
	dir := t.TempDir()
	statePath := filepath.Join(dir, "state.json")
	corrupt := []byte("{not json")
	if err := os.WriteFile(statePath, corrupt, 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := NewStore(dir); err == nil {
		t.Fatal("expected NewStore to fail on corrupt state.json instead of resetting it")
	}

	got, _ := os.ReadFile(statePath)
	if string(got) != string(corrupt) {
		t.Fatalf("corrupt state.json was modified: %q", got)
	}
}

func TestPruneSnapshots_KeepsNewest(t *testing.T) {
	dir := t.TempDir()
	statePath := filepath.Join(dir, "state.json")
	if err := os.WriteFile(statePath, []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := 0; i < MaxSnapshots+5; i++ {
		if _, err := snapshotState(dir, statePath, base.Add(time.Duration(i)*time.Second)); err != nil {
			t.Fatal(err)
		}
	}
	snaps, _ := filepath.Glob(filepath.Join(dir, SnapshotsDir, "state-*.json"))
	if len(snaps) != MaxSnapshots {
		t.Fatalf("expected %d snapshots, got %d", MaxSnapshots, len(snaps))
	}
}

func TestWriteFileAtomic_LeavesNoTempFiles(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "x.json")
	if err := writeFileAtomic(p, []byte("one"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := writeFileAtomic(p, []byte("two"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(p)
	if string(got) != "two" {
		t.Fatalf("got %q", got)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Fatalf("expected only x.json, found %d entries", len(entries))
	}
}
