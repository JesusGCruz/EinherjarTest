package service

import (
	"context"
	"fmt"
	"time"

	"code.nochebuena.dev/einherjar/contracts/logging"
	postgres "code.nochebuena.dev/einherjar/db-postgres"
	"github.com/JesusGCruz/internal/catalog/dto"
	"github.com/JesusGCruz/internal/catalog/model"
	"github.com/JesusGCruz/internal/catalog/repository"
	"github.com/JesusGCruz/internal/catalog/util"
)

type Image interface {
	// Posible cambio, ya que Create solo utiliza el ProductID.
	Create(ctx context.Context, in model.Image) (dto.ImageDetails, error)
	Update(ctx context.Context, in model.Image) (dto.ImageDetails, error)
	Delete(ctx context.Context, in model.Image) error
}

// Con las imagenes será diferente, ya que debemos crear el registro en la db,
// además de guardar la img en minio. El repo de product será para validaciones de existencias.
type image struct {
	logger    logging.Logger
	uow       postgres.UnitOfWork
	repoImaDB repository.ImageDB
	repoImaSM repository.ImageSM
	repoProd  repository.Product
}

var _ Image = (*image)(nil)

func NewImage(
	logger logging.Logger,
	uow postgres.UnitOfWork,
	repoImaDB repository.ImageDB,
	repoImaSM repository.ImageSM,
	repoProd repository.Product,
) Image {
	return &image{
		logger:    logger,
		uow:       uow,
		repoImaDB: repoImaDB,
		repoImaSM: repoImaSM,
		repoProd:  repoProd,
	}
}

// No creo que esto sea correcto, tal vez debería ir dentro del model de la imagen.
var bucketName string = "products"

// Create debe seguir el siguiente flujo para "crear" una imagen de manera correcta,
// en caso de que un solo paso falle todo se debe cancelar:
//   - Verificar si el producto al que se hace referencia existe.
//   - Generar el link para guardar en minio
//   - Crear el registro en la db
func (s *image) Create(ctx context.Context, in model.Image) (dto.ImageDetails, error) {
	// Get ya devuelve un xerrors si el producto no existe.
	_, err := s.repoProd.Get(ctx, in.ProductID)
	if err != nil {
		return dto.ImageDetails{}, err
	}

	// Generamos los 2 ids que ocupa nuestra imagen (una para db y otra minio)
	id := util.NewID()
	objectKey := newObjectKey(bucketName, in.ProductID, id)

	// Generamos primero el link para guardar,
	// ya que si esto falla es innecesario intentar guardar el registro en la db.
	expires := 10 * time.Minute
	urlPut, err := s.repoImaSM.PresignedPutObject(ctx, objectKey, expires)
	if err != nil {
		return dto.ImageDetails{}, err
	}

	// Ahora declaramos el modelo de la imagen que se va a crear en la db
	now := time.Now().UTC()
	created := model.Image{
		ID:        id,
		ObjectKey: objectKey,
		ProductID: in.ProductID,
		Status:    "PENDING",
		CreatedAt: now,
		UpdatedAt: now,
	}
	// Guardamos ese registro en la db
	err = s.repoImaDB.Create(ctx, created)
	if err != nil {
		return dto.ImageDetails{}, err
	}

	// Declaramos la variable que, como todo salio bien,
	// tendrá todos los datos que necesitamos retornar.
	// (tal vez sea necesario una func FromImage)
	out := dto.FromImageAndURL(created, urlPut, expires.String())

	s.logger.WithContext(ctx).Info("Image creada", "image_id", out.ID)
	return out, nil
}

// Update va a funcionar casi igual que Create, pero aún así debe seguir un flujo concreto:
//   - Verificar que el objeto exista
//   - Generar el link para actualizar
//   - Actualizar el registro en la db
//
// Aunque solo pueda actualizar la Imagen como tal y no los registros de la db.
func (s *image) Update(ctx context.Context, in model.Image) (dto.ImageDetails, error) {
	// Verificar si el objeto existe
	_, err := s.repoProd.Get(ctx, in.ProductID)
	if err != nil {
		return dto.ImageDetails{}, err
	}

	var out dto.ImageDetails
	expires := 10 * time.Minute
	// Esta vez usaremos uow para:
	// 	- Obtener los datos de la imagen que se va a actualizar
	// 	- Generar el link para actualizar
	// 	- Actualizar los campos de la db
	// Aunque no sé hasta que punto es correcto meter minio al uow
	if err := s.uow.Do(ctx, func(ctx context.Context) error {
		i, err := s.repoImaDB.Get(ctx, in.ID)
		if err != nil {
			return err
		}

		urlPut, err := s.repoImaSM.PresignedPutObject(ctx, i.ObjectKey, expires)
		if err != nil {
			return err
		}

		updated := model.Image{
			ID:        i.ID,
			ObjectKey: i.ObjectKey,
			ProductID: i.ProductID,
			Status:    i.Status,
			CreatedAt: i.CreatedAt,
			UpdatedAt: time.Now().UTC(),
		}
		err = s.repoImaDB.Update(ctx, updated)
		if err != nil {
			return err
		}

		// tal vez debería volver a hacer el get

		out = dto.FromImageAndURL(updated, urlPut, expires.String())
		return nil
	}); err != nil {
		return dto.ImageDetails{}, err
	}

	s.logger.WithContext(ctx).Info("Image actualizada", "image_id", out.ID)
	return out, nil
}

// Investigar como hacer un rollback en caso de que una falle.
// Por ejemplo que sí se elimine de minio, pero no de la db.
func (s *image) Delete(ctx context.Context, in model.Image) error {
	_, err := s.repoProd.Get(ctx, in.ProductID)
	if err != nil {
		return err
	}

	if err = s.repoImaSM.RemoveObject(ctx, newObjectKey(bucketName, in.ProductID, in.ID)); err != nil {
		return err
	}

	if err = s.repoImaDB.Delete(ctx, in.ID); err != nil {
		return err
	}

	s.logger.WithContext(ctx).Info("Image eliminada", "image_id", in.ID)
	return nil
}

func newObjectKey(bucketName, productID, imageID string) string {
	return fmt.Sprintf("%v/%v/%v.jpg", bucketName, productID, imageID)
}
