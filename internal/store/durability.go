package store

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// SnapshotsDir is the sub-directory of the data dir holding startup snapshots of state.json.
const SnapshotsDir = "snapshots"

// MaxSnapshots is how many startup snapshots are retained.
const MaxSnapshots = 20

// writeFileAtomic writes data to path via a temp file + fsync + rename so a crash or
// container stop mid-write can never leave a truncated file behind.
func writeFileAtomic(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := func() { _ = os.Remove(tmpName) }

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		cleanup()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		cleanup()
		return err
	}
	if err := tmp.Close(); err != nil {
		cleanup()
		return err
	}
	if err := os.Chmod(tmpName, perm); err != nil {
		cleanup()
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		cleanup()
		return err
	}
	if d, err := os.Open(dir); err == nil {
		_ = d.Sync()
		_ = d.Close()
	}
	return nil
}

// snapshotState copies an existing state.json into dataDir/snapshots before the
// process touches it, keeping the newest MaxSnapshots copies. Every deploy restarts
// the process, so every deploy gets a restorable point-in-time copy.
func snapshotState(dataDir, statePath string, now time.Time) (string, error) {
	data, err := os.ReadFile(statePath)
	if os.IsNotExist(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	snapDir := filepath.Join(dataDir, SnapshotsDir)
	if err := os.MkdirAll(snapDir, 0o755); err != nil {
		return "", err
	}
	name := fmt.Sprintf("state-%s.json", now.UTC().Format("20060102T150405.000000000Z"))
	dst := filepath.Join(snapDir, name)
	if err := writeFileAtomic(dst, data, 0o644); err != nil {
		return "", err
	}
	pruneSnapshots(snapDir, MaxSnapshots)
	return dst, nil
}

func pruneSnapshots(snapDir string, keep int) {
	entries, err := os.ReadDir(snapDir)
	if err != nil {
		return
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasPrefix(e.Name(), "state-") && strings.HasSuffix(e.Name(), ".json") {
			names = append(names, e.Name())
		}
	}
	if len(names) <= keep {
		return
	}
	sort.Strings(names) // timestamped names sort chronologically
	for _, n := range names[:len(names)-keep] {
		_ = os.Remove(filepath.Join(snapDir, n))
	}
}
