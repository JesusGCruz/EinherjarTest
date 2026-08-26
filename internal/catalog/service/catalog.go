package service

import (
	"context"
	"time"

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
	ps, err := s.repoPro.List(ctx, page, limit)
	if err != nil {
		return nil, err
	}

	// Ya que tengo la información de "todos" los productos,
	// hago el proceso de Get, pero por cada product.
	out := make([]dto.ProductDetails, 0, len(ps))
	for _, p := range ps {
		// Obtenemos las imágenes de ESE producto
		ims, err := s.repoImaDB.ListByProductID(ctx, p.ID)
		if err != nil {
			return nil, err
		}

		// Generamos los URLs de ESAS imágenes
		expires := 10 * time.Minute
		urls, err := s.repoImaSM.PresignedListObjects(ctx, ims, expires)
		if err != nil {
			return nil, err
		}

		// Concatenamos los imageIDs con los URLs
		imagesInfo := make([]dto.ImageInfo, 0, len(ims))
		for i := range len(urls) {
			ii := dto.ImageInfo{
				ID:      ims[i].ID,
				URL:     urls[i],
				Expires: expires.String(),
			}
			imagesInfo = append(imagesInfo, ii)
		}

		// Concatenamos la información de ESTE producto,
		// la información de sus imágenes y sus respectivos links.
		pd := dto.ProductDetails{
			ID:         p.ID,
			Name:       p.Name,
			Stock:      p.Stock,
			CreatedAt:  p.CreatedAt,
			UpdatedAt:  p.UpdatedAt,
			ImagesInfo: imagesInfo,
		}

		// Guardamos ESTE producto en la lista de TODOS los productos,
		// que es lo que nos pidió el cliente.
		out = append(out, pd)
	}

	return out, nil
}

// Flujo de extracción de la información:
//   - Información del producto
//   - Información de sus imagenes asociadas
//   - URL de cada una de sus imágenes
//
// Una vez que tenga la información:
//   - Guardar toda la información del producto
//   - Guardar solo el ID de la información de la imagen
//   - Guardar el URL de la imagen
//
// Toda la información guardada será la retornada
func (s *catalog) Get(ctx context.Context, productID string) (dto.ProductDetails, error) {
	// Información del producto
	p, err := s.repoPro.Get(ctx, productID)
	if err != nil {
		return dto.ProductDetails{}, err
	}

	// Información de las imágenes asociadas
	images, err := s.repoImaDB.ListByProductID(ctx, productID)
	if err != nil {
		return dto.ProductDetails{}, err
	}

	// URLs de las imágenes
	expires := 10 * time.Minute
	urls, err := s.repoImaSM.PresignedListObjects(ctx, images, expires)
	if err != nil {
		return dto.ProductDetails{}, err
	}

	imagesInfo := make([]dto.ImageInfo, 0, len(urls))
	for i := range len(urls) {
		ii := dto.ImageInfo{
			ID:      images[i].ID,
			URL:     urls[i],
			Expires: expires.String(),
		}
		imagesInfo = append(imagesInfo, ii)
	}

	// "Juntar" la información
	out := dto.ProductDetails{
		ID:         p.ID,
		Name:       p.Name,
		Stock:      p.Stock,
		CreatedAt:  p.CreatedAt,
		UpdatedAt:  p.UpdatedAt,
		ImagesInfo: imagesInfo,
	}

	return out, nil
}
