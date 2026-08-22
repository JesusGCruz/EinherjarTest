package auth

import (
	"code.nochebuena.dev/einherjar/contracts/logging"
	"code.nochebuena.dev/einherjar/web/server"
)

func Wire(logger logging.Logger, srv server.Server) error {
	// srv.Use(authjwt.AuthMiddleware(logger, ))
	return nil
}