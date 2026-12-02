package storage

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// DocumentStorage abstracts private PDF storage (Supabase Storage in production, local disk in dev fallback).
type DocumentStorage interface {
	Save(ctx context.Context, objectPath string, data []byte, contentType string) error
	Read(ctx context.Context, objectPath string) ([]byte, error)
	BackendName() string
}

// SupabaseStorage stores and retrieves private objects via Supabase Storage REST API.
type SupabaseStorage struct {
	baseURL        string
	serviceRoleKey string
	bucket         string
	client         *http.Client
}

func NewSupabaseStorage(baseURL, serviceRoleKey, bucket string) *SupabaseStorage {
	return &SupabaseStorage{
		baseURL:        strings.TrimRight(baseURL, "/"),
		serviceRoleKey: serviceRoleKey,
		bucket:         bucket,
		client:         &http.Client{Timeout: 30 * time.Second},
	}
}

func (s *SupabaseStorage) BackendName() string {
	return "supabase_storage"
}

func (s *SupabaseStorage) Save(ctx context.Context, objectPath string, data []byte, contentType string) error {
	cleanPath := strings.TrimLeft(filepath.ToSlash(filepath.Clean(objectPath)), "/")
	url := fmt.Sprintf("%s/storage/v1/object/%s/%s", s.baseURL, s.bucket, cleanPath)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+s.serviceRoleKey)
	req.Header.Set("apikey", s.serviceRoleKey)
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("x-upsert", "true")

	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("supabase storage upload failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return fmt.Errorf("supabase storage upload returned %d: %s", resp.StatusCode, string(body))
	}
	return nil
}

func (s *SupabaseStorage) Read(ctx context.Context, objectPath string) ([]byte, error) {
	cleanPath := strings.TrimLeft(filepath.ToSlash(filepath.Clean(objectPath)), "/")
	url := fmt.Sprintf("%s/storage/v1/object/%s/%s", s.baseURL, s.bucket, cleanPath)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+s.serviceRoleKey)
	req.Header.Set("apikey", s.serviceRoleKey)

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("supabase storage read failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("supabase storage read returned %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 15*1024*1024))
}

// LocalStorage stores private PDFs on local disk when Supabase Storage is not configured.
type LocalStorage struct {
	baseDir string
}

func NewLocalStorage(baseDir string) *LocalStorage {
	return &LocalStorage{baseDir: baseDir}
}

func (l *LocalStorage) BackendName() string {
	return "local_storage"
}

func (l *LocalStorage) resolvePath(objectPath string) (string, error) {
	clean := filepath.Clean(strings.TrimLeft(objectPath, "/"))
	if strings.HasPrefix(clean, "..") || filepath.IsAbs(clean) {
		return "", fmt.Errorf("invalid storage path")
	}
	full := filepath.Join(l.baseDir, clean)
	absBase, err := filepath.Abs(l.baseDir)
	if err != nil {
		return "", err
	}
	absFull, err := filepath.Abs(full)
	if err != nil {
		return "", err
	}
	if !strings.HasPrefix(absFull, absBase+string(filepath.Separator)) && absFull != absBase {
		return "", fmt.Errorf("storage path escapes base directory")
	}
	return absFull, nil
}

func (l *LocalStorage) Save(_ context.Context, objectPath string, data []byte, _ string) error {
	fullPath, err := l.resolvePath(objectPath)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(fullPath), 0o750); err != nil {
		return err
	}
	return os.WriteFile(fullPath, data, 0o600)
}

func (l *LocalStorage) Read(_ context.Context, objectPath string) ([]byte, error) {
	fullPath, err := l.resolvePath(objectPath)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(fullPath)
}
