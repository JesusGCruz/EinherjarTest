package catalog

import (
	"code.nochebuena.dev/einherjar/contracts/logging"
	"code.nochebuena.dev/einherjar/core/launcher"
	"code.nochebuena.dev/einherjar/core/valid"
	postgres "code.nochebuena.dev/einherjar/db-postgres"
	storageminio "code.nochebuena.dev/einherjar/storage-minio"
	"code.nochebuena.dev/einherjar/web/server"
	"github.com/JesusGCruz/internal/catalog/handler"
	"github.com/JesusGCruz/internal/catalog/repository"
	"github.com/JesusGCruz/internal/catalog/service"
	"github.com/go-chi/chi/v5"
)

func Wire(lc launcher.Launcher,
	srv server.Server,
	logger logging.Logger,
	validator valid.Validator,
	db postgres.Component,
	blob storageminio.Component,
) {
	// El repo de products solo sabe de bases de datos,
	// es su unica responsabilidad y la hace bien.
	repoP := repository.NewProduct(db)
	repoISM := repository.NewImageSM(blob)
	repoIDB := repository.NewImageDB(db)

	uow := postgres.NewUnitOfWork(logger, db)
	// Así mismo, el service no conoce de imagenes u otras db,
	// se encarga de hacer solo lo suyo, solo productos.
	svcP := service.NewProduct(logger, repoP, uow)
	// Service que orquesta todas las opeaciones que incluya la módificación
	// de imágenes.
	svcI := service.NewImage(logger, uow, repoIDB, repoISM, repoP)
	// Service encargado de las consultas de información,
	// combina los datos dispersos de los 3 repos en una sola respuesta.
	svcC := service.NewCatalog(logger, uow, repoP, repoIDB, repoISM)

	// Entonces sus handlers solo satisfacen las necesidades de su service.
	hP := handler.NewProduct(logger, validator, svcP)
	// Handler Image ahora solo se encarga de las operaciones propias de las imagenes.
	hI := handler.NewImage(logger, validator, svcI)
	// Handler encargado de los Get, implementa directamente el svc de Catalog
	hC := handler.NewCatalog(logger, validator, svcC)

	lc.BeforeStart(func() error {
		srv.Route("/api/v2/products", func(r chi.Router) {
			r.Post("/", hP.Create)
			r.Post("/{product_id}/images", hI.Create)
			r.Put("/{product_id}/images/{image_id}", hI.Update)
			r.Delete("/{product_id}/images/{image_id}", hI.Delete)
			r.Get("/", hC.List)
			r.Get("/{id}", hC.Get)
			r.Put("/{id}", hP.Update)
			r.Delete("/{id}", hP.Delete)
		})
		return nil
	})
}
