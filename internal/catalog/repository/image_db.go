package repository

import (
	"context"

	postgres "code.nochebuena.dev/einherjar/db-postgres"
	"github.com/JesusGCruz/internal/catalog/model"
)

type ImageDB interface {
	Create(ctx context.Context, i model.Image) error
}

type imagedb struct {
	db postgres.Provider
}

var _ ImageDB = (*imagedb)(nil)

func NewImageDB(db postgres.Provider) ImageDB {
	return &imagedb{
		db: db,
	}
}

func (r *imagedb) Create(ctx context.Context, i model.Image) error {
	const q = `
	INSERT INTO images (image_id, object_key, product_id, status, created_at)
	VALUES ($1, $2, $3, $4, $5)
	`
	_, err := r.db.GetExecutor(ctx).Exec(ctx, q,
		i.ID, i.ObjectKey, i.ProductID, i.Status, i.CreatedAt,
	)
	if err != nil {
		return r.db.HandleError(err)
	}

	return nil
}
