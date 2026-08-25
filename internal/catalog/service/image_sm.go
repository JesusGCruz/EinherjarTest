package service

import (
	"context"
	"time"

	"code.nochebuena.dev/einherjar/contracts/logging"
	"github.com/JesusGCruz/internal/catalog/repository"
	"github.com/JesusGCruz/internal/catalog/util"
)

// Ya no es funcional, eliminacion pronta
type ImageSM interface {
	PresignedPutObject(ctx context.Context, objectKey string) (string, error)
	PresignedGetObject(ctx context.Context, objectKey string) (string, error)
	PresignedListObjects(ctx context.Context, objectKeys []string) ([]string, error)
}

type imagesm struct {
	logger logging.Logger
	repo   repository.ImageSM
}

var _ ImageSM = (*imagesm)(nil)
var expirationMinutes time.Duration = 5 * time.Minute

func NewImageSM(logger logging.Logger, repo repository.ImageSM) ImageSM {
	return &imagesm{logger: logger, repo: repo}
}

func (s *imagesm) PresignedPutObject(ctx context.Context, objectKey string) (string, error) {
	// i := model.Image{
	// 	ObjectKey: objectKey,
	// }

	// return s.repo.PresignedPutObject(ctx, i, expirationMinutes)
	return "", nil
}

func (s *imagesm) PresignedGetObject(ctx context.Context, objectKey string) (string, error) {
	// if objectKey == "" {
	// 	return "", xerrors.InvalidInput("image_id no puede estar vacio")
	// }

	// i := model.Image{
	// 	ID: objectKey,
	// }
	// u, err := s.repo.PresignedGetObject(ctx, i, expirationMinutes)
	// if err != nil {
	// 	if e, ok := errors.AsType[*xerrors.Err](err); ok {
	// 		switch e.Code() {
	// 		case xerrors.ErrNotFound:
	// 			return "", nil
	// 		default:
	// 			return "", err
	// 		}
	// 	}
	// }

	// s.logger.Info("URL de imagen generado", "image_id", objectKey, "expires", expirationMinutes)
	return "", nil
}

func (s *imagesm) PresignedListObjects(ctx context.Context, objectKeys []string) ([]string, error) {
	bucketNames := make([]string, len(objectKeys))
	imageIDs := make([]string, len(objectKeys))

	for i, id := range objectKeys {
		bucketName, objectName := util.SplitImageKey(id)
		bucketNames[i] = bucketName
		imageIDs[i] = objectName
	}

	return s.repo.PresignedListObjects(ctx, bucketNames, imageIDs, expirationMinutes)
}
