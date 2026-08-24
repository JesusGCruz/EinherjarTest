package repository

import (
	"context"
	"time"

	storageminio "code.nochebuena.dev/einherjar/storage-minio"
	"github.com/JesusGCruz/internal/catalog/model"
	"github.com/JesusGCruz/internal/catalog/util"
	miniogo "github.com/minio/minio-go/v7"
)

// Debería transferir un model.Image, pero hay errores tecnicos
type Image interface {
	PresignedPutObject(ctx context.Context, i model.Image, expires time.Duration) (string, error)
	PresignedGetObject(ctx context.Context, i model.Image, expires time.Duration) (string, error)
	PresignedListObjects(ctx context.Context, bucketNames []string, objectKeys []string, expires time.Duration) ([]string, error)
}

type image struct {
	sm storageminio.Component
}

var _ Image = (*image)(nil)

func NewImage(sm storageminio.Component) Image {
	return &image{sm: sm}
}

func (r *image) PresignedPutObject(ctx context.Context, i model.Image, expires time.Duration) (string, error) {
	bucketName, objectName := util.SplitImageKey(i.ObjectKey)
	client := r.sm.Native()

	u, err := client.PresignedPutObject(ctx, bucketName, objectName, expires)
	if err != nil {
		return "", r.sm.HandleError(err)
	}
	return u.String(), nil
}

func (r *image) PresignedGetObject(ctx context.Context, i model.Image, expires time.Duration) (string, error) {
	bucketName, objectName := util.SplitImageKey(i.ID)

	err := objectExists(r, ctx, bucketName, objectName)
	if err != nil {
		return "", r.sm.HandleError(err)
	}

	u, err := r.sm.PresignedGetObject(ctx, bucketName, objectName, expires, nil)
	if err != nil {
		return "", r.sm.HandleError(err)
	}
	return u.String(), nil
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
