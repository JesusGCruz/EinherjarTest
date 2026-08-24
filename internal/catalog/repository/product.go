package repository

import (
	"context"

	postgres "code.nochebuena.dev/einherjar/db-postgres"
	"github.com/JesusGCruz/internal/catalog/model"
)

// Usamos interface que puede utilizar service, como solo conoce esto
// cualquiera que cumpla la interface lo podrá usar service, como una db fake
type Product interface {
	Create(ctx context.Context, p model.Product) error
	List(ctx context.Context, page, limit int64) ([]model.Product, error)
	Get(ctx context.Context, id string) (model.Product, error)
	Update(ctx context.Context, p model.Product) error
	Delete(ctx context.Context, id string) error
}

// Sin exportar porque para afuera solo van las interface
type product struct {
	db postgres.Provider
}

var _ Product = (*product)(nil)

func NewProduct(db postgres.Provider) Product {
	return &product{db: db}
}

func (r *product) Create(ctx context.Context, p model.Product) error {
	const q = `
	INSERT INTO products (product_id, name, stock, created_at, updated_at)
	VALUES ($1, $2, $3, $4, $5);
	`

	_, err := r.db.GetExecutor(ctx).Exec(ctx, q,
		p.ID, p.Name, p.Stock, p.CreatedAt, p.UpdatedAt,
	)
	if err != nil {
		return postgres.HandleError(err)
	}

	return nil
}

func (r *product) List(ctx context.Context, page, limit int64) ([]model.Product, error) {
	const q = `
	SELECT product_id, name, stock, created_at, updated_at
	FROM products
	ORDER BY name
	LIMIT $1
	OFFSET $2;`

	/*
	 offset - los primeros N numeros que se quieren omitir.
	 Se optiene restando 1 al numero de pagina y multiplicando por el limit
	 (la cantidad de datos que se quieren).

	 Ej. obteniendo los primeros 5 datos de la segunda pagina (datos del 6 al 10):
	  ((2) - 1) * (5) = 5 // así omite los primeros 5
	*/
	offset := (page - 1) * limit
	rows, err := r.db.GetExecutor(ctx).Query(ctx, q, limit, offset)
	if err != nil {
		return nil, r.db.HandleError(err)
	}
	defer rows.Close()

	// Los productos obtenidos como rows se escanean para convertirlos en
	// un slice de model.Product. Si alguno no se puede escanear se cancela todo.
	out := []model.Product{}
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, r.db.HandleError(err)
		}
		out = append(out, p)
	}

	if err = rows.Err(); err != nil {
		return nil, postgres.HandleError(err)
	}

	return out, nil
}

func (r *product) Get(ctx context.Context, id string) (model.Product, error) {
	const q = `
	SELECT product_id, name, stock, created_at, updated_at
	FROM products
	WHERE product_id = $1;`

	// Al ser solo un producto (una row), no se usa for y se escanea directamente.
	p, err := scanProduct(r.db.GetExecutor(ctx).QueryRow(ctx, q, id))
	if err != nil {
		return model.Product{}, r.db.HandleError(err)
	}
	return p, nil
}

func (r *product) Update(ctx context.Context, p model.Product) error {
	const q = `
	UPDATE products 
	SET name = $1, stock = $2, updated_at = $3
	WHERE product_id = $4;`

	_, err := r.db.GetExecutor(ctx).Exec(ctx, q,
		p.Name, p.Stock, p.UpdatedAt, p.ID,
	)

	return postgres.HandleError(err)
}

func (r *product) Delete(ctx context.Context, id string) error {
	const q = `DELETE FROM products WHERE product_id = $1`
	_, err := r.db.GetExecutor(ctx).Exec(ctx, q, id)
	return r.db.HandleError(err)
}
