package repository

import (
	"context"

	postgres "code.nochebuena.dev/einherjar/db-postgres"
	"github.com/JesusGCruz/internal/catalog/model"
)

type ImageDB interface {
	Create(ctx context.Context, i model.Image) error
	ListByProductID(ctx context.Context, productID string) ([]model.Image, error)
	Get(ctx context.Context, id string) (model.Image, error)
	Update(ctx context.Context, i model.Image) error
	Delete(ctx context.Context, id string) error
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

func (r *imagedb) Get(ctx context.Context, id string) (model.Image, error) {
	const q = `
	SELECT image_id, object_key, product_id, status, created_at, updated_at
	FROM images
	WHERE image_id = $1
	`
	i, err := scanImage(r.db.GetExecutor(ctx).QueryRow(ctx, q, id))
	if err != nil {
		return model.Image{}, r.db.HandleError(err)
	}

	return i, nil
}

func (r *imagedb) ListByProductID(ctx context.Context, productID string) ([]model.Image, error) {
	const q = `
	SELECT image_id, object_key, product_id, status, created_at, updated_at
	FROM images
	WHERE product_id = $1
	`
	rows, err := r.db.GetExecutor(ctx).Query(ctx, q, productID)
	if err != nil {
		return nil, r.db.HandleError(err)
	}

	var out []model.Image
	for rows.Next() {
		i, err := scanImage(rows)
		if err != nil {
			return nil, r.db.HandleError(err)
		}
		out = append(out, i)
	}

	if err := rows.Err(); err != nil {
		return nil, r.db.HandleError(err)
	}

	return out, nil
}

func (r *imagedb) Update(ctx context.Context, i model.Image) error {
	const q = `
	UPDATE images
	SET updated_at = $1
	WHERE image_id = $2;
	`
	_, err := r.db.GetExecutor(ctx).Exec(ctx, q, i.UpdatedAt, i.ID)
	if err != nil {
		return r.db.HandleError(err)
	}

	return nil
}

func (r *imagedb) Delete(ctx context.Context, id string) error {
	const q = `
	DELETE FROM images
	WHERE image_id = $1
	`
	_, err := r.db.GetExecutor(ctx).Exec(ctx, q, id)
	if err != nil {
		return r.db.HandleError(err)
	}

	return nil
}
