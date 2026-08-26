package service

import (
	"context"
	"strings"
	"time"

	"code.nochebuena.dev/einherjar/contracts/logging"
	"code.nochebuena.dev/einherjar/core/xerrors"
	postgres "code.nochebuena.dev/einherjar/db-postgres"
	"github.com/JesusGCruz/internal/catalog/model"
	"github.com/JesusGCruz/internal/catalog/repository"
	"github.com/JesusGCruz/internal/catalog/util"
)

type Product interface {
	Create(ctx context.Context, in model.Product) (model.Product, error)
	List(ctx context.Context, page, limit int64) ([]model.Product, error)
	Get(ctx context.Context, id string) (model.Product, error)
	Update(ctx context.Context, in model.Product) (model.Product, error)
	Delete(ctx context.Context, id string) error
}

type product struct {
	logger logging.Logger
	repoP  repository.Product
	uow    postgres.UnitOfWork
}

var _ Product = (*product)(nil)

func NewProduct(logger logging.Logger, repoP repository.Product, uow postgres.UnitOfWork) Product {
	return &product{logger: logger, repoP: repoP, uow: uow}
}

func (s *product) Create(ctx context.Context, in model.Product) (model.Product, error) {
	// Se limpia el nombre para quitar espacios en blanco al inicio/fin,
	// o si son puros espacios devolvemos un error.
	name, err := cleanName(in.Name)
	if err != nil {
		return model.Product{}, err
	}

	now := time.Now().UTC()
	// Creamos el model.Product que se guardará en la db,
	// con la fecha y hora de este momento, en formato UTC.
	created := model.Product{
		ID:    util.NewID(),
		Name:  name,
		Stock: in.Stock,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.repoP.Create(ctx, created); err != nil {
		return model.Product{}, err
	}

	s.logger.WithContext(ctx).Info("Producto Creado", "product_id", created.ID)

	return created, nil
}

func (s *product) List(ctx context.Context, page, limit int64) ([]model.Product, error) {
	// Se comprueba que los valores de page y limit sean validos, devolviendo un xerror si no.
	if page <= 0 {
		return nil, xerrors.InvalidInput("page debe ser mayor o igual a 1")
	}
	if limit <= 0 {
		return nil, xerrors.InvalidInput("limit debe ser mayor o igual a 1")
	}

	return s.repoP.List(ctx, page, limit)
}

func (s *product) Get(ctx context.Context, id string) (model.Product, error) {
	return s.repoP.Get(ctx, id)
}

func (s *product) Update(ctx context.Context, in model.Product) (model.Product, error) {
	// Limpiamos el nombre por el mismo caso de Create.
	name, err := cleanName(in.Name)
	if err != nil {
		return model.Product{}, err
	}

	// Se crea la variable donde estarán los datos del model.Product que se actualizó.
	// Debe estar afuera del uow para que sea accesible una vez que este termine.
	var out model.Product
	if err = s.uow.Do(ctx, func(ctx context.Context) error {
		updated := model.Product{
			ID:        in.ID,
			Name:      name,
			Stock:     in.Stock,
			CreatedAt: in.CreatedAt,
			UpdatedAt: time.Now().UTC(),
		}
		if err := s.repoP.Update(ctx, updated); err != nil {
			return err
		}

		var err error
		// Una vez que se actualizó con exito; se busca en la db para comprobar los cambios.
		// Se declara err antes porque si se usa el operador ":=" out tambien será considerado
		// una nueva variable, entonces la que declaramos antes de todo nunca se inicializa.
		out, err = s.repoP.Get(ctx, in.ID)
		return err
	}); err != nil {
		return model.Product{}, err
	}

	s.logger.WithContext(ctx).Info("Producto Actualizado", "product_id", out.ID)
	return out, nil
}

func (s *product) Delete(ctx context.Context, id string) error {
	if err := s.repoP.Delete(ctx, id); err != nil {
		return err
	}
	s.logger.WithContext(ctx).Info("Product Eliminado", "product_id", id)
	return nil
}

func cleanName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if name == "" {
		return "", xerrors.InvalidInput("name no puede ser solo espacios")
	}
	return name, nil
}
