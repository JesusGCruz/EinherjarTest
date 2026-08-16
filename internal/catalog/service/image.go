package service

import (
	"context"
	"net/url"
	"time"

	"code.nochebuena.dev/einherjar/contracts/logging"
	"github.com/JesusGCruz/internal/catalog/repository"
)

type Image interface {
	PresignedGetObject(ctx context.Context, id string) (*url.URL, error)
}

type image struct {
	logger logging.Logger
	repo   repository.Image
}

var _ Image = (*image)(nil)

func NewImage(logger logging.Logger, repo repository.Image) Image {
	return &image{logger: logger, repo: repo}
}

func (s *image) PresignedGetObject(ctx context.Context, id string) (*url.URL, error) {
	u, err := s.repo.PresignedGetObject(ctx, id, 15*time.Minute)
	return u, err
}
