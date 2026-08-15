// Package config carga la configuración de arranque de todo-api desde el entorno.
//
// Los Config de los componentes de Einherjar (server.Config, dbsqlite.Config, …)
// se componen tal cual como campos anidados, así sus tags EINHERJAR_* se cargan
// junto con los campos APP_* de la app en un solo env.Parse. Toda variable que se
// declare aquí tiene que estar documentada en .env.example, en lock-step.
package config

import (
	"code.nochebuena.dev/einherjar/core/launcher"
	"code.nochebuena.dev/einherjar/core/logz"
	postgres "code.nochebuena.dev/einherjar/db-postgres"
	storageminio "code.nochebuena.dev/einherjar/storage-minio"
	"code.nochebuena.dev/einherjar/web/health"
	"code.nochebuena.dev/einherjar/web/server"
	"github.com/caarlos0/env/v11"
)

// Config es la configuración resuelta. caarlos0/env baja recursivamente a los
// Config del framework y llena sus tags EINHERJAR_* en la misma pasada.
type Config struct {
	AppEnv string `env:"APP_ENV" envDefault:"local"`

	// Config de componentes del framework — compuestos tal cual; sus tags
	// EINHERJAR_* se cargan con este mismo env.Parse.
	Launcher     launcher.Config // EINHERJAR_COMPONENT_STOP_TIMEOUT
	Log          logz.Config     // EINHERJAR_LOG_*
	Server       server.Config   // EINHERJAR_SERVER_* (incl. EINHERJAR_SERVER_CORS_ORIGINS)
	Health       health.Config   // EINHERJAR_HEALTH_CHECK_TIMEOUT
	Postgres     postgres.Config
	StorageMinio storageminio.Config
}

func Load() (Config, error) {
	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}
