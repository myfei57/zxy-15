package cluster

import (
	"os"
	"path/filepath"
	"testing"

	"confighub/internal/item"
	"confighub/internal/quota"
)

// newRuntime builds a minimal namespace runtime for testing the write path.
func newRuntime(t *testing.T, capacity int64) *NamespaceRuntime {
	t.Helper()
	dir := t.TempDir()
	metaDir := filepath.Join(dir, "meta")
	if err := os.MkdirAll(metaDir, 0o755); err != nil {
		t.Fatalf("mkdir meta: %v", err)
	}
	store, err := item.NewStore(item.Options{DataDir: dir, MetaDir: metaDir})
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })
	return &NamespaceRuntime{
		Store: store,
		Quota: quota.NewManager(capacity, ""),
	}
}

// TestWriteItemRejectsOverQuotaBeforeDisk verifies that an over-capacity write
// is rejected outright and never reaches the journal.
func TestWriteItemRejectsOverQuotaBeforeDisk(t *testing.T) {
	const capacity = 16
	rt := newRuntime(t, capacity)

	// Fill the namespace up to capacity.
	if err := writeItem(rt, "ns", "k1", "1234567890123456", 0); err != nil {
		t.Fatalf("fill write: %v", err)
	}
	if got := rt.Quota.Used(); got != capacity {
		t.Fatalf("used = %d, want %d", got, capacity)
	}

	// Any further write must be rejected.
	err := writeItem(rt, "ns", "k2", "x", 0)
	if err == nil {
		t.Fatal("over-quota write accepted")
	}

	// The rejected key must not exist in the store and must not be accounted.
	if rt.Store.Has("k2") {
		t.Fatal("rejected write landed on disk")
	}
	if got := rt.Quota.Used(); got != capacity {
		t.Fatalf("used after rejection = %d, want %d (quota leaked)", got, capacity)
	}
	if _, ok := rt.Quota.Size("k2"); ok {
		t.Fatal("rejected write was accounted against quota")
	}
}

// TestWriteItemAcceptsAtCapacity confirms a write that exactly fits still succeeds.
func TestWriteItemAcceptsAtCapacity(t *testing.T) {
	const capacity = 8
	rt := newRuntime(t, capacity)

	if err := writeItem(rt, "ns", "k", "12345678", 0); err != nil {
		t.Fatalf("write at capacity: %v", err)
	}
	if got := rt.Quota.Used(); got != capacity {
		t.Fatalf("used = %d, want %d", got, capacity)
	}
	if _, ok := rt.Store.Get("k"); !ok {
		t.Fatal("accepted write missing from store")
	}
}
