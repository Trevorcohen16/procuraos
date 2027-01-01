package supplier

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestFilesystemObjectStorePutOpenDelete(t *testing.T) {
	store, err := NewFilesystemObjectStore(filepath.Join(t.TempDir(), "private"))
	if err != nil {
		t.Fatal(err)
	}
	key := "org-123/supplier-456/0123456789abcdef0123456789abcdef0123456789abcdef"
	payload := []byte("private supplier document")
	stored, err := store.Put(context.Background(), key, bytes.NewReader(payload), 1024, "application/pdf")
	if err != nil {
		t.Fatalf("Put: %v", err)
	}
	if stored.Size != int64(len(payload)) {
		t.Fatalf("size = %d", stored.Size)
	}
	if stored.SHA256 != sha256.Sum256(payload) {
		t.Fatal("digest must be calculated from stored bytes")
	}

	reader, err := store.Open(context.Background(), key)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	got, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	if err := reader.Close(); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("read bytes = %q", got)
	}

	if err := store.Delete(context.Background(), key); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := store.Open(context.Background(), key); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("Open after Delete error = %v, want not-exist", err)
	}
}

func TestFilesystemObjectStoreRejectsOversizeAndCleansTemporaryFile(t *testing.T) {
	root := filepath.Join(t.TempDir(), "private")
	store, err := NewFilesystemObjectStore(root)
	if err != nil {
		t.Fatal(err)
	}
	key := "org-123/supplier-456/0123456789abcdef0123456789abcdef0123456789abcdef"
	if _, err := store.Put(context.Background(), key, bytes.NewReader([]byte("12345")), 4, "application/pdf"); !errors.Is(err, ErrObjectTooLarge) {
		t.Fatalf("Put error = %v, want ErrObjectTooLarge", err)
	}
	entries, err := os.ReadDir(filepath.Join(root, "org-123", "supplier-456"))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("temporary files remain after rejected upload: %v", entries)
	}
}

func TestFilesystemObjectStoreRejectsUnsafeKeys(t *testing.T) {
	store, err := NewFilesystemObjectStore(filepath.Join(t.TempDir(), "private"))
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{
		"../outside/0123456789abcdef0123456789abcdef0123456789abcdef",
		"org/supplier/../../etc/passwd",
		"org/supplier/0123456789ABCDEF0123456789ABCDEF0123456789ABCDEF",
	} {
		if _, err := store.Put(context.Background(), key, bytes.NewReader([]byte("x")), 10, "application/pdf"); err == nil {
			t.Fatalf("Put accepted unsafe key %q", key)
		}
		if _, err := store.Open(context.Background(), key); err == nil {
			t.Fatalf("Open accepted unsafe key %q", key)
		}
		if err := store.Delete(context.Background(), key); err == nil {
			t.Fatalf("Delete accepted unsafe key %q", key)
		}
	}
}

func TestFilesystemObjectStoreHonorsCanceledContext(t *testing.T) {
	store, err := NewFilesystemObjectStore(filepath.Join(t.TempDir(), "private"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	key := "org-123/supplier-456/0123456789abcdef0123456789abcdef0123456789abcdef"
	if _, err := store.Put(ctx, key, bytes.NewReader([]byte("x")), 10, "application/pdf"); !errors.Is(err, context.Canceled) {
		t.Fatalf("Put error = %v, want context.Canceled", err)
	}
}

func TestFilesystemObjectStorePutDoesNotOverwriteExistingObject(t *testing.T) {
	store, err := NewFilesystemObjectStore(filepath.Join(t.TempDir(), "private"))
	if err != nil {
		t.Fatal(err)
	}
	key := "org-123/supplier-456/0123456789abcdef0123456789abcdef0123456789abcdef"
	original := []byte("original supplier document")
	if _, err := store.Put(context.Background(), key, bytes.NewReader(original), 1024, "application/pdf"); err != nil {
		t.Fatalf("initial Put: %v", err)
	}
	if _, err := store.Put(context.Background(), key, bytes.NewReader([]byte("replacement")), 1024, "application/pdf"); err == nil {
		t.Fatal("Put replaced an existing object; want collision error")
	}
	reader, err := store.Open(context.Background(), key)
	if err != nil {
		t.Fatalf("Open original object: %v", err)
	}
	got, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	if err := reader.Close(); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, original) {
		t.Fatalf("existing object changed: got %q", got)
	}
}

func TestFilesystemObjectStoreRejectsNamespaceSymlinkEscape(t *testing.T) {
	base := t.TempDir()
	rootPath := filepath.Join(base, "private")
	outside := filepath.Join(base, "outside")
	if err := os.MkdirAll(outside, 0700); err != nil {
		t.Fatal(err)
	}
	store, err := NewFilesystemObjectStore(rootPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(rootPath, "org-123")); err != nil {
		t.Fatal(err)
	}
	key := "org-123/supplier-456/0123456789abcdef0123456789abcdef0123456789abcdef"
	if _, err := store.Put(context.Background(), key, bytes.NewReader([]byte("private")), 1024, "application/pdf"); err == nil {
		t.Fatal("Put followed a namespace symlink outside the private root")
	}
	entries, err := os.ReadDir(outside)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("outside directory was modified: %v", entries)
	}
}
