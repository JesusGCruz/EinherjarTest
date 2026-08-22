package wire

import (
	"net/http"
	// "os"
	"strings"

	// authjwt "code.nochebuena.dev/einherjar/auth-jwt"
	"code.nochebuena.dev/einherjar/core/launcher"
	"code.nochebuena.dev/einherjar/core/logz"
	"code.nochebuena.dev/einherjar/core/valid"
	dbpos "code.nochebuena.dev/einherjar/db-postgres"
	storageminio "code.nochebuena.dev/einherjar/storage-minio"
	"code.nochebuena.dev/einherjar/web/mw"
	"code.nochebuena.dev/einherjar/web/server"
	"github.com/JesusGCruz/internal/config"
)

func Run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	logCfg := cfg.Log
	logCfg.StaticArgs = []any{"service", "framework-test", "env", cfg.AppEnv}
	logger := logz.New(logCfg)

	// DataBase (PostgreSQL) Instance
	db := dbpos.New(logger, cfg.Postgres)

	// Object Storage Instance
	blob := storageminio.New(logger, cfg.StorageMinio)

	// Validator Instance
	validator := valid.New(valid.WithMessageProvider(valid.SpanishMessages))

	// CORS en local allow-all, en ambientes fuera de local nunca usar el *
	var corsMW func(http.Handler) http.Handler
	if strings.EqualFold(cfg.AppEnv, "local") {
		corsMW = mw.CORSAllowAll()
	} else {
		corsMW = mw.CORS(cfg.Server.CORSOrigins)
	}
	limiter := mw.NewInMemoryRateLimiterStore(40, 10)

	// Server Instance
	// srv := web.New(logger)
	srv := server.New(logger, cfg.Server,
		server.WithMiddleware(
			mw.Recover(logger),
			mw.RequestLogger(logger),
			mw.IPRateLimit(limiter, logger),
			mw.UserRateLimit(limiter, logger),
			corsMW,
		),
	)
	// signer := authjwt.NewHMACSigner([]byte(os.Getenv("JWT_SECRET")))
	// srv.Use(authjwt.AuthMiddleware(logger, signer, []string{"/login", "/health"}))
	// srv.Use(authmw.EnrichmentMiddleware(logger, &service.Enricher{}))

	lc := launcher.New(logger, cfg.Launcher)
	lc.Append(db, blob, srv)

	withHealth(lc, srv, logger, cfg.Health, db, blob)
	withCatalog(lc, srv, logger, validator, db, blob)

	return lc.Run()
}
