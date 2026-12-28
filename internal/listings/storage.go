package listings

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

	"alquilerbackend/internal/config"
)

type ImageStore interface {
	Save(ctx context.Context, name string, data []byte) (string, error)
	Delete(ctx context.Context, url string) error
}

type LocalImageStore struct {
	dir string
}

func NewLocalImageStore(dir string) *LocalImageStore {
	return &LocalImageStore{dir: dir}
}

func (s *LocalImageStore) Save(_ context.Context, name string, data []byte) (string, error) {
	if err := os.MkdirAll(s.dir, 0755); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(s.dir, name), data, 0644); err != nil {
		return "", err
	}
	return "/uploads/" + name, nil
}

func (s *LocalImageStore) Delete(_ context.Context, url string) error {
	return os.Remove(filepath.Join(s.dir, filepath.Base(url)))
}

type SupabaseImageStore struct {
	url        string
	serviceKey string
	bucket     string
	client     *http.Client
}

func NewSupabaseImageStore(url, serviceKey, bucket string) *SupabaseImageStore {
	return &SupabaseImageStore{
		url:        strings.TrimRight(url, "/"),
		serviceKey: serviceKey,
		bucket:     bucket,
		client:     &http.Client{Timeout: 30 * time.Second},
	}
}

func (s *SupabaseImageStore) Save(ctx context.Context, name string, data []byte) (string, error) {
	endpoint := s.url + "/storage/v1/object/" + s.bucket + "/" + name
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+s.serviceKey)
	req.Header.Set("Content-Type", "image/webp")
	req.Header.Set("x-upsert", "false")
	res, err := s.client.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return "", fmt.Errorf("supabase storage (%d): %s", res.StatusCode, strings.TrimSpace(string(body)))
	}
	return s.url + "/storage/v1/object/public/" + s.bucket + "/" + name, nil
}

func (s *SupabaseImageStore) Delete(ctx context.Context, url string) error {
	name := url[strings.LastIndex(url, "/")+1:]
	endpoint := s.url + "/storage/v1/object/" + s.bucket + "/" + name
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+s.serviceKey)
	res, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
		return fmt.Errorf("supabase storage delete (%d): %s", res.StatusCode, strings.TrimSpace(string(body)))
	}
	return nil
}

func NewImageStore(cfg config.Config) (ImageStore, error) {
	if cfg.SupabaseStorage == "supabase" {
		if cfg.SupabaseURL == "" || cfg.SupabaseServiceKey == "" || cfg.SupabaseBucket == "" {
			return nil, fmt.Errorf("SUPABASE_URL, SUPABASE_SECRET_KEY y SUPABASE_BUCKET son obligatorios con SUPABASE_STORAGE=supabase")
		}
		return NewSupabaseImageStore(cfg.SupabaseURL, cfg.SupabaseServiceKey, cfg.SupabaseBucket), nil
	}
	return NewLocalImageStore(cfg.UploadDir), nil
}
