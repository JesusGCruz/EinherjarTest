package repository

import (
	"context"
	"net/url"
	"time"

	storageminio "code.nochebuena.dev/einherjar/storage-minio"
	"github.com/JesusGCruz/internal/catalog/model"
	miniogo "github.com/minio/minio-go/v7"
)

type Image interface {
	Upload(ctx context.Context, i model.Image) error
	PresignedGetObject(ctx context.Context, bucketName string, id string, expires time.Duration) (*url.URL, error)
	PresignedListObjects(ctx context.Context, bucketNames []string, ids []string, expires time.Duration) ([]string, error)
}

type image struct {
	sm storageminio.Component
}

var _ Image = (*image)(nil)

func NewImage(sm storageminio.Component) Image {
	return &image{sm: sm}
}

func (r *image) Upload(ctx context.Context, i model.Image) error {

	return nil
}

func (r *image) PresignedGetObject(ctx context.Context, bucketName string, id string, expires time.Duration) (*url.URL, error) {
	err := objectExists(r, ctx, bucketName, id)
	if err != nil {
		return &url.URL{}, r.sm.HandleError(err)
	}

	u, err := r.sm.PresignedGetObject(ctx, "products", id, expires, nil)
	if err != nil {
		return &url.URL{}, r.sm.HandleError(err)
	}
	return u, nil
}

func (r *image) PresignedListObjects(ctx context.Context, bucketNames []string, ids []string, expires time.Duration) ([]string, error) {
	out := make([]string, len(ids))
	for i := 0; i < len(ids); i++ {
		err := objectExists(r, ctx, bucketNames[i], ids[i])
		if err != nil {
			continue
		}
		u, err := r.sm.PresignedGetObject(ctx, bucketNames[i], ids[i], expires, nil)
		if err != nil {
			return nil, r.sm.HandleError(err)
		}
		out[i] = u.String()
	}

	return out, nil
}

func objectExists(r *image, ctx context.Context, bucketName, id string) error {
	_, err := r.sm.Native().StatObject(ctx, bucketName, id, miniogo.StatObjectOptions{})
	return err
}
