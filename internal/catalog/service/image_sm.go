package service

import (
	"context"
	"errors"
	"time"

	"code.nochebuena.dev/einherjar/contracts/logging"
	"code.nochebuena.dev/einherjar/core/xerrors"
	"github.com/JesusGCruz/internal/catalog/model"
	"github.com/JesusGCruz/internal/catalog/repository"
	"github.com/JesusGCruz/internal/catalog/util"
)

type ImageSM interface {
	PresignedPutObject(ctx context.Context, id string) (string, error)
	PresignedGetObject(ctx context.Context, id string) (string, error)
	PresignedListObjects(ctx context.Context, ids []string) ([]string, error)
}

type imagesm struct {
	logger logging.Logger
	repo   repository.Image
}

var _ ImageSM = (*imagesm)(nil)
var expirationMinutes time.Duration = 3 * time.Minute

func NewImage(logger logging.Logger, repo repository.Image) ImageSM {
	return &imagesm{logger: logger, repo: repo}
}

func (s *imagesm) PresignedPutObject(ctx context.Context, id string) (string, error) {
	idComplete := "products/" + id + ".jpg"
	i := model.Image{
		ID: idComplete,
	}

	return s.repo.PresignedPutObject(ctx, i, expirationMinutes)
}

func (s *imagesm) PresignedGetObject(ctx context.Context, id string) (string, error) {
	if id == "" {
		return "", xerrors.InvalidInput("image_id no puede estar vacio")
	}

	i := model.Image{
		ID: id,
	}
	u, err := s.repo.PresignedGetObject(ctx, i, expirationMinutes)
	if err != nil {
		if e, ok := errors.AsType[*xerrors.Err](err); ok {
			switch e.Code() {
			case xerrors.ErrNotFound:
				return "", nil
			default:
				return "", err
			}
		}
	}

	s.logger.Info("URL de imagen generado", "image_id", id, "expires", expirationMinutes)
	return u, nil
}

func (s *imagesm) PresignedListObjects(ctx context.Context, ids []string) ([]string, error) {
	bucketNames := make([]string, len(ids))
	imageIDs := make([]string, len(ids))

	for i, id := range ids {
		bucketName, objectName := util.SplitImageID(id)
		bucketNames[i] = bucketName
		imageIDs[i] = objectName
	}

	return s.repo.PresignedListObjects(ctx, bucketNames, imageIDs, expirationMinutes)
}
