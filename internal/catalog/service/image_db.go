package service

import (
	"context"
	"fmt"
	"time"

	"code.nochebuena.dev/einherjar/contracts/logging"
	postgres "code.nochebuena.dev/einherjar/db-postgres"
	"github.com/JesusGCruz/internal/catalog/model"
	"github.com/JesusGCruz/internal/catalog/repository"
	"github.com/JesusGCruz/internal/catalog/util"
)

type ImageDB interface {
	Create(ctx context.Context, in model.Image) (model.Image, error)
}

func NewImageDB(logger logging.Logger, repoImg repository.ImageDB, repoPro repository.Product, uow postgres.UnitOfWork) ImageDB {
	return &imagedb{
		logger:  logger,
		repoImg: repoImg,
		repoPro: repoPro,
		uow:     uow,
	}
}

type imagedb struct {
	logger  logging.Logger
	repoImg repository.ImageDB
	repoPro repository.Product
	uow     postgres.UnitOfWork
}

var _ ImageDB = (*imagedb)(nil)

func (s *imagedb) Create(ctx context.Context, in model.Image) (model.Image, error) {
	id := util.NewID()
	now := time.Now().UTC()

	var out model.Image
	err := s.uow.Do(ctx, func(ctx context.Context) error {
		_, err := s.repoPro.Get(ctx, in.ProductID)
		if err != nil {
			return err
		}

		out = model.Image{
			ID:        id,
			ObjectKey: fmt.Sprintf("products/%v.jpg", in.ProductID),
			ProductID: in.ProductID,
			Status:    "PENDING",
			CreatedAt: now,
			UpdatedAt: now,
		}

		if err = s.repoImg.Create(ctx, out); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return model.Image{}, err
	}

	s.logger.WithContext(ctx).Info("Imagen creada en db", "image_id", out.ObjectKey)
	return out, nil
}
