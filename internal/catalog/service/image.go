package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"code.nochebuena.dev/einherjar/contracts/logging"
	"code.nochebuena.dev/einherjar/core/xerrors"
	"github.com/JesusGCruz/internal/catalog/repository"
)

type Image interface {
	PresignedGetObject(ctx context.Context, id string) (string, error)
	PresignedListObjects(ctx context.Context, ids []string) ([]string, error)
}

type image struct {
	logger logging.Logger
	repo   repository.Image
}

var _ Image = (*image)(nil)

func NewImage(logger logging.Logger, repo repository.Image) Image {
	return &image{logger: logger, repo: repo}
}

func (s *image) PresignedGetObject(ctx context.Context, id string) (string, error) {
	if id == "" {
		return "", xerrors.InvalidInput("image_id no puede estar vacio")
	}

	parts := splitImageId(id)
	expires := 1 * time.Minute
	u, err := s.repo.PresignedGetObject(ctx, parts[0], parts[1], expires)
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

	s.logger.Info("URL de imagen generado", "image_id", id, "expires", expires)
	return u.String(), nil
}

func (s *image) PresignedListObjects(ctx context.Context, ids []string) ([]string, error) {
	bucketNames := make([]string, len(ids))
	imageIDs := make([]string, len(ids))

	for i, id := range ids {
		parts := splitImageId(id)
		bucketNames[i] = parts[0]
		imageIDs[i] = parts[1]
	}

	return s.repo.PresignedListObjects(ctx, bucketNames, imageIDs, 10*time.Minute)
}

func splitImageId(id string) []string {
	parts := make([]string, 2)
	parts = strings.Split(id, "/")
	return parts
}
