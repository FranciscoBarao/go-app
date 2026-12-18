package tests

import (
	"context"
	"sync"

	"github.com/FranciscoBarao/catalog/internal/media"
)

type fakeMediaStore struct {
	mu         sync.Mutex
	upload     media.Upload
	info       media.ObjectInfo
	headErr    error
	deleteErr  error
	deleteKeys []string
	publicBase string
}

func newFakeMediaStore() *fakeMediaStore {
	return &fakeMediaStore{
		upload: media.Upload{
			Method:    "PUT",
			URL:       "http://media.test/put",
			Headers:   map[string]string{"Content-Type": "image/webp"},
			ExpiresIn: 300,
		},
		info:       media.ObjectInfo{ContentType: "image/webp", Size: 1024},
		publicBase: "http://localhost:9000/catalog",
	}
}

func (f *fakeMediaStore) Presign(_ context.Context, _ string, contentType string) (media.Upload, error) {
	upload := f.upload
	if upload.Headers == nil {
		upload.Headers = map[string]string{}
	}
	upload.Headers["Content-Type"] = contentType
	return upload, nil
}

func (f *fakeMediaStore) Head(_ context.Context, _ string) (media.ObjectInfo, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.info, f.headErr
}

func (f *fakeMediaStore) Delete(_ context.Context, key string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.deleteKeys = append(f.deleteKeys, key)
	return f.deleteErr
}

func (f *fakeMediaStore) PublicURL(key string) string {
	return f.publicBase + "/" + key
}

func (f *fakeMediaStore) IsPublicURL(rawURL string) bool {
	return len(rawURL) >= len(f.publicBase) && rawURL[:len(f.publicBase)] == f.publicBase
}
