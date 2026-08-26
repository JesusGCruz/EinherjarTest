package service

import (
	"context"

	"code.nochebuena.dev/einherjar/contracts/logging"
	postgres "code.nochebuena.dev/einherjar/db-postgres"
	"github.com/JesusGCruz/internal/catalog/dto"
	"github.com/JesusGCruz/internal/catalog/repository"
)

// Catalog es el service encargado de la obtención, union y
// orden de la información.
type Catalog interface {
	// List debe devolver toda la información de los productos,
	// las imagenes que estos tengan asociadas y el ID de dicha imagen.
	List(ctx context.Context, page, limit int64) ([]dto.ProductDetails, error)
	// Lo mismo que List, pero de un unico producto
	Get(ctx context.Context, productID string) (dto.ProductDetails, error)
}

type catalog struct {
	logger    logging.Logger
	uow       postgres.UnitOfWork
	repoPro   repository.Product
	repoImaDB repository.ImageDB
	repoImaSM repository.ImageSM
}

var _ Catalog = (*catalog)(nil)

func NewCatalog(
	logger logging.Logger,
	uow postgres.UnitOfWork,
	repoPro repository.Product,
	repoImaDB repository.ImageDB,
	repoImaSM repository.ImageSM,
) Catalog {
	return &catalog{
		logger:    logger,
		uow:       uow,
		repoPro:   repoPro,
		repoImaDB: repoImaDB,
		repoImaSM: repoImaSM,
	}
}

func (s *catalog) List(ctx context.Context, page, limit int64) ([]dto.ProductDetails, error) {
	return nil, nil
}

// Flujo de extracción de la información:
// 	- Información del producto
// 	- Información de sus imagenes asociadas
// 	- URL de cada una de sus imágenes
// Una vez que tenga la información:
// 	- Guardar toda la información del producto
// 	- Guardar solo el ID de la información de la imagen
// 	- Guardar el URL de la imagen
// Toda la información guardada será la retornada
func (s *catalog) Get(ctx context.Context, productID string) (dto.ProductDetails, error) {
	p, err := s.repoPro.Get(ctx, productID)
	if err != nil {
		return dto.ProductDetails{}, err
	}

	_ = p
	return dto.ProductDetails{}, nil
}
