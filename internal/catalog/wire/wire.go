package catalog

import (
	"code.nochebuena.dev/einherjar/contracts/logging"
	"code.nochebuena.dev/einherjar/core/launcher"
	"code.nochebuena.dev/einherjar/core/valid"
	postgres "code.nochebuena.dev/einherjar/db-postgres"
	storageminio "code.nochebuena.dev/einherjar/storage-minio"
	"code.nochebuena.dev/einherjar/web/server"
	handlerA "github.com/JesusGCruz/internal/auth/handler"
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
	repoP := repository.NewProduct(db)
	repoI := repository.NewImage(blob)
	svcP := service.NewProduct(logger, repoP, postgres.NewUnitOfWork(logger, db))
	svcI := service.NewImage(logger, repoI)
	hP := handler.NewProduct(logger, validator, svcP, svcI)
	hI := handler.NewImage(logger, validator, svcI)
	hA := handlerA.NewAuthTest(logger)

	lc.BeforeStart(func() error {
		srv.Post("/login", hA.Login)
		srv.Route("/api/v2/products", func(r chi.Router) {
			r.Post("/", hP.Create)
			r.Post("/{id}/images", hI.PutObject)
			r.Get("/", hP.List)
			r.Get("/{id}", hP.Get)
			r.Put("/{id}", hP.Update)
			r.Delete("/{id}", hP.Delete)
		})
		return nil
	})
}
