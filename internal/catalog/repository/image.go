package repository

import (
	"context"
	"net/url"
	"time"

	minio "code.nochebuena.dev/einherjar/storage-minio"
	"github.com/JesusGCruz/internal/catalog/model"
)

type Image interface {
	Upload(ctx context.Context, i model.Image) error
	PresignedGetObject(ctx context.Context, id string, expires time.Duration) (*url.URL, error)
}

type image struct {
	sm minio.Provider
}

var _ Image = (*image)(nil)

func NewImage(sm minio.Provider) Image {
	return &image{sm: sm}
}

func (r *image) Upload(ctx context.Context, i model.Image) error {

	return nil
}

func (r *image) PresignedGetObject(ctx context.Context, id string, expires time.Duration) (*url.URL, error) {
	u, err := r.sm.PresignedGetObject(ctx, "products", id, expires, nil)
	if err != nil {
		return &url.URL{}, r.sm.HandleError(err)
	}
	return u, nil
}
