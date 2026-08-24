package wire

import (
	"os"

	authjwt "code.nochebuena.dev/einherjar/auth-jwt"
	"code.nochebuena.dev/einherjar/auth/authmw"
	"code.nochebuena.dev/einherjar/contracts/logging"
	"code.nochebuena.dev/einherjar/core/launcher"
	"code.nochebuena.dev/einherjar/web/server"
	"github.com/JesusGCruz/internal/auth/service"
	auth "github.com/JesusGCruz/internal/auth/wire"
)

func withAuth(lc launcher.Launcher, logger logging.Logger, srv server.Server) {
	userEnricher := service.NewIdentityEnricher("userRepo")
	signer := authjwt.NewHMACSigner([]byte(os.Getenv("JWT_SECRET")))
	
	srv.Use(authjwt.AuthMiddleware(logger, signer, []string{"/login", "/health"}))
	// Aún sigue pidiendo el token en rutas publicas, aún no sé el porqué
	srv.Use(authmw.EnrichmentMiddleware(logger, userEnricher))

	lc.BeforeStart(func() error {
		auth.Wire(logger, srv)
		return nil
	})
}
