package repository

import (
	"context"

	postgres "code.nochebuena.dev/einherjar/db-postgres"
	"github.com/JesusGCruz/internal/catalog/model"
)

type Image interface {
	Create(ctx context.Context, i model.Image) error
	Delete(ctx context.Context, id string) error
}

type image struct {
	db postgres.Provider
}

var _ Image = (*image)(nil)

func NewImage(db postgres.Provider) Image {
	return &image{db: db}
}

func (r *image) Create(ctx context.Context, i model.Image) error {
	q := `INSERT INTO images (image_id, status, created_at) VALUES ($1, $2, $3);`
	_, err := r.db.GetExecutor(ctx).Exec(ctx, q, i.ID, i.Status, i.CreatedAt)
	if err != nil {
		return r.db.HandleError(err)
	}
	return nil
}

func (r *image) Delete(ctx context.Context, id string) error {
	return nil
}
