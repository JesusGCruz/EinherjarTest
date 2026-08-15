package service

import (
	"context"
	"time"

	"code.nochebuena.dev/einherjar/contracts/logging"
	postgres "code.nochebuena.dev/einherjar/db-postgres"
	"github.com/JesusGCruz/internal/catalog/model"
	"github.com/JesusGCruz/internal/catalog/repository"
)

type Image interface {
	Create(ctx context.Context, in model.Image) (model.Image, error)
}

type image struct {
	logger logging.Logger
	repo   repository.Image
	uow    postgres.UnitOfWork
}

var _ Image = (*image)(nil)

func NewImage(logger logging.Logger, repo repository.Image, uow postgres.UnitOfWork) Image {
	return &image{logger: logger, repo: repo, uow: uow}
}

func (s *image) Create(ctx context.Context, in model.Image) (model.Image, error) {
	i := model.Image{
		ID:        in.ID,
		Status:    "PENDING",
		CreatedAt: time.Now().UTC(),
	}
	if err := s.repo.Create(ctx, i); err != nil {
		return model.Image{}, err
	}

	s.logger.WithContext(ctx).Info("Image Creada", "image_id", i.ID)
	return i, nil
}
