package supplier

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

var (
	ErrObjectTooLarge   = errors.New("private object exceeds maximum size")
	ErrInvalidObjectKey = errors.New("invalid private object key")
)

// FilesystemObjectStore is a private, self-hostable ObjectStore implementation.
// The configured root must be on a private volume not served by the web server.
// Keys are constrained to the generated organization/supplier/opaque-token form.
type FilesystemObjectStore struct {
	root string
}

func NewFilesystemObjectStore(root string) (*FilesystemObjectStore, error) {
	root = strings.TrimSpace(root)
	if root == "" {
		return nil, errors.New("private object store root is required")
	}
	absolute, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("resolve private object store root: %w", err)
	}
	if err := os.MkdirAll(absolute, 0700); err != nil {
		return nil, fmt.Errorf("create private object store root: %w", err)
	}
	if err := os.Chmod(absolute, 0700); err != nil {
		return nil, fmt.Errorf("restrict private object store root permissions: %w", err)
	}
	return &FilesystemObjectStore{root: absolute}, nil
}

func (s *FilesystemObjectStore) Put(ctx context.Context, key string, body io.Reader, maxBytes int64, contentType string) (StoredObject, error) {
	var result StoredObject
	if s == nil || s.root == "" || body == nil || maxBytes < 1 || maxBytes > 25*1024*1024 || !validStorageKey(key) || !validDocumentContentType(contentType) {
		return result, ErrInvalidInput
	}
	if err := ctx.Err(); err != nil {
		return result, err
	}
	root, err := os.OpenRoot(s.root)
	if err != nil {
		return result, fmt.Errorf("open private object root: %w", err)
	}
	defer root.Close()

	dir := filepath.ToSlash(filepath.Dir(key))
	// Create each namespace segment relative to the rooted directory. The
	// root itself is private (0700), and newly created child directories are
	// private (0700) as well.
	current := ""
	for _, segment := range strings.Split(dir, "/") {
		if segment == "" || segment == "." || segment == ".." {
			return result, ErrInvalidObjectKey
		}
		if current == "" {
			current = segment
		} else {
			current += "/" + segment
		}
		if err := root.Mkdir(current, 0700); err != nil && !errors.Is(err, os.ErrExist) {
			return result, fmt.Errorf("create private object namespace: %w", err)
		}
		child, err := root.OpenRoot(current)
		if err != nil {
			return result, fmt.Errorf("open private object namespace: %w", err)
		}
		if err := child.Close(); err != nil {
			return result, fmt.Errorf("close private object namespace: %w", err)
		}
	}
	token, err := randomObjectToken()
	if err != nil {
		return result, err
	}
	temp := dir + "/.upload-" + token
	file, err := root.OpenFile(temp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return result, fmt.Errorf("create private object temporary file: %w", err)
	}
	keepTemp := true
	defer func() {
		_ = file.Close()
		if keepTemp {
			_ = root.Remove(temp)
		}
	}()

	hash := sha256.New()
	limited := &contextReader{ctx: ctx, reader: io.LimitReader(body, maxBytes+1)}
	written, err := io.Copy(io.MultiWriter(file, hash), limited)
	if err != nil {
		return result, fmt.Errorf("write private object: %w", err)
	}
	if written > maxBytes {
		return result, ErrObjectTooLarge
	}
	if written == 0 {
		return result, ErrInvalidStoredObject
	}
	if err := ctx.Err(); err != nil {
		return result, err
	}
	if err := file.Sync(); err != nil {
		return result, fmt.Errorf("sync private object: %w", err)
	}
	if err := file.Close(); err != nil {
		return result, fmt.Errorf("close private object: %w", err)
	}
	// Reserve the final key with O_EXCL using the rooted API. Go 1.24's
	// os.Root does not yet provide Link; using os.Link with absolute paths
	// would bypass the root's traversal protections. Metadata is registered
	// only after Put returns, so the reserved object is not yet addressable
	// through the application document API while its bytes are copied.
	source, err := root.Open(temp)
	if err != nil {
		return result, fmt.Errorf("open private upload temporary file: %w", err)
	}
	destination, err := root.OpenFile(key, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		_ = source.Close()
		return result, fmt.Errorf("reserve private object key without overwrite: %w", err)
	}
	published := false
	defer func() {
		_ = source.Close()
		_ = destination.Close()
		if !published {
			_ = root.Remove(key)
		}
	}()
	if _, err := io.Copy(destination, source); err != nil {
		return result, fmt.Errorf("publish private object bytes: %w", err)
	}
	if err := destination.Sync(); err != nil {
		return result, fmt.Errorf("sync published private object: %w", err)
	}
	if err := destination.Close(); err != nil {
		return result, fmt.Errorf("close published private object: %w", err)
	}
	if err := source.Close(); err != nil {
		return result, fmt.Errorf("close private upload temporary file: %w", err)
	}
	if err := root.Remove(temp); err != nil {
		return result, fmt.Errorf("remove private upload temporary file: %w", err)
	}
	keepTemp = false
	published = true
	result.Size = written
	copy(result.SHA256[:], hash.Sum(nil))
	return result, nil
}

func (s *FilesystemObjectStore) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	if s == nil || s.root == "" || !validStorageKey(key) {
		return nil, ErrInvalidObjectKey
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(s.root)
	if err != nil {
		return nil, fmt.Errorf("open private object root: %w", err)
	}
	file, err := root.Open(key)
	if err != nil {
		_ = root.Close()
		if errors.Is(err, os.ErrNotExist) {
			return nil, os.ErrNotExist
		}
		return nil, fmt.Errorf("open private object: %w", err)
	}
	return &rootedReadCloser{File: file, root: root}, nil
}

func (s *FilesystemObjectStore) Delete(ctx context.Context, key string) error {
	if s == nil || s.root == "" || !validStorageKey(key) {
		return ErrInvalidObjectKey
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	root, err := os.OpenRoot(s.root)
	if err != nil {
		return fmt.Errorf("open private object root: %w", err)
	}
	defer root.Close()
	if err := root.Remove(key); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("delete private object: %w", err)
	}
	return nil
}

func validStorageKey(key string) bool {
	parts := strings.Split(key, "/")
	if len(parts) != 3 || !validObjectNamespaceSegment(parts[0]) || !validObjectNamespaceSegment(parts[1]) || len(parts[2]) != 48 {
		return false
	}
	_, err := hex.DecodeString(parts[2])
	return err == nil && strings.ToLower(parts[2]) == parts[2]
}

func randomObjectToken() (string, error) {
	var random [24]byte
	if _, err := rand.Read(random[:]); err != nil {
		return "", fmt.Errorf("generate temporary object name: %w", err)
	}
	return hex.EncodeToString(random[:]), nil
}

type contextReader struct {
	ctx    context.Context
	reader io.Reader
}

func (r *contextReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.reader.Read(p)
}

type rootedReadCloser struct {
	*os.File
	root *os.Root
}

func (r *rootedReadCloser) Close() error {
	fileErr := r.File.Close()
	rootErr := r.root.Close()
	if fileErr != nil {
		return fileErr
	}
	return rootErr
}
