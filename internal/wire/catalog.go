package wire

import (
	"code.nochebuena.dev/einherjar/contracts/logging"
	"code.nochebuena.dev/einherjar/core/launcher"
	"code.nochebuena.dev/einherjar/core/valid"
	postgres "code.nochebuena.dev/einherjar/db-postgres"
	storageminio "code.nochebuena.dev/einherjar/storage-minio"
	"code.nochebuena.dev/einherjar/web/server"
	"github.com/JesusGCruz/internal/catalog/wire"
)

func withCatalog(lc launcher.Launcher, srv server.Server, logger logging.Logger, validator valid.Validator, db postgres.Component, blob storageminio.Component) {
	lc.BeforeStart(func() error {
		catalog.Wire(lc, srv, logger, validator, db, blob)
		return nil
	})
}
