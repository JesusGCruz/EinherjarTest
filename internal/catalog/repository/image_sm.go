package repository

import (
	"context"
	"time"

	storageminio "code.nochebuena.dev/einherjar/storage-minio"
	"github.com/JesusGCruz/internal/catalog/model"
	"github.com/JesusGCruz/internal/catalog/util"
	miniogo "github.com/minio/minio-go/v7"
)

// Debería transferir un model.ImageSM, pero hay errores tecnicos
type ImageSM interface {
	PresignedPutObject(ctx context.Context, objectKey string, expires time.Duration) (string, error)
	PresignedGetObject(ctx context.Context, objectKey string, expires time.Duration) (string, error)
	PresignedListObjects(ctx context.Context, objectKeys []model.Image, expires time.Duration) ([]string, error)
	RemoveObject(ctx context.Context, objectkey string) error
}

type imagesm struct {
	sm storageminio.Component
}

var _ ImageSM = (*imagesm)(nil)

func NewImageSM(sm storageminio.Component) ImageSM {
	return &imagesm{sm: sm}
}

func (r *imagesm) PresignedPutObject(ctx context.Context, objectKey string, expires time.Duration) (string, error) {
	bucketName, objectName := util.SplitImageKey(objectKey)
	client := r.sm.Native()

	u, err := client.PresignedPutObject(ctx, bucketName, objectName, expires)
	if err != nil {
		return "", r.sm.HandleError(err)
	}
	return u.String(), nil
}

func (r *imagesm) PresignedGetObject(ctx context.Context, objectKey string, expires time.Duration) (string, error) {
	bucketName, objectName := util.SplitImageKey(objectKey)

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

func (r *imagesm) PresignedListObjects(ctx context.Context, objectKeys []model.Image, expires time.Duration) ([]string, error) {
	out := make([]string, 0, len(objectKeys))
	for _, i := range objectKeys {
		bucketName, objectName := util.SplitImageKey(i.ObjectKey)
		err := objectExists(r, ctx, bucketName, objectName)
		if err != nil {
			continue
		}

		u, err := r.sm.PresignedGetObject(ctx, bucketName, objectName, expires, nil)
		if err != nil {
			return nil, r.sm.HandleError(err)
		}
		out = append(out, u.String())
	}

	return out, nil
}

func (r *imagesm) RemoveObject(ctx context.Context, objectkey string) error {
	bucketName, key := util.SplitImageKey(objectkey)
	if err := objectExists(r, ctx, bucketName, key); err != nil {
		return err
	}

	if err := r.sm.RemoveObject(ctx, bucketName, key, miniogo.RemoveObjectOptions{}); err != nil {
		return r.sm.HandleError(err)
	}

	return nil
}

// objectExists retorna un xerror si el objeto indicado no existe o no es accesible.
// Se acaba de detectar que esto no va en repo, las validaciones se hacen en service,
// por tiempo se dejará así, pero será agregado a los todos.
func objectExists(r *imagesm, ctx context.Context, bucketName, key string) error {
	_, err := r.sm.Native().StatObject(ctx, bucketName, key, miniogo.StatObjectOptions{})
	return r.sm.HandleError(err)
}
