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

type Image interface {
	Create(ctx context.Context, in model.Image) (model.ImageURL, error)
	Update(ctx context.Context, in model.Image) (model.ImageURL, error)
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
func (s *image) Create(ctx context.Context, in model.Image) (model.ImageURL, error) {
	// Get ya devuelve un xerrors si el producto no existe.
	_, err := s.repoProd.Get(ctx, in.ProductID)
	if err != nil {
		return model.ImageURL{}, err
	}

	// Generamos los 2 ids que ocupa nuestra imagen (una para db y otra minio)
	id := util.NewID()
	objectKey := fmt.Sprintf("%v/%v/%v.jpg", bucketName, in.ProductID, id)

	// Generamos primero el link para guardar,
	// ya que si esto falla es innecesario intentar guardar el registro en la db.
	urlPut, err := s.repoImaSM.PresignedPutObject(ctx, objectKey, 10*time.Minute)
	if err != nil {
		return model.ImageURL{}, err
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
		return model.ImageURL{}, err
	}

	// Declaramos la variable que, como todo salio bien,
	// tendrá todos los datos que necesitamos retornar.
	// (tal vez sea necesario una func FromImage)
	out := model.ImageURL{
		Image: created,
		URL:   urlPut,
	}

	return out, nil
}

// Update va a funcionar casi igual que Create, pero aún así debe seguir un flujo concreto:
//   - Verificar que el objeto exista
//   - Generar el link para actualizar
//   - Actualizar el registro en la db
//
// Aunque solo pueda actualizar la Imagen como tal y no los registros de la db.
func (s *image) Update(ctx context.Context, in model.Image) (model.ImageURL, error) {
	// Verificar si el objeto existe
	_, err := s.repoProd.Get(ctx, in.ProductID)
	if err != nil {
		return model.ImageURL{}, err
	}

	var out model.ImageURL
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

		out = model.ImageURL{
			Image: updated,
			URL:   urlPut,
		}
		return nil
	}); err != nil {
		return model.ImageURL{}, err
	}

	return out, nil
}
