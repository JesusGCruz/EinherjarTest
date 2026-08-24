package auth

import (
	"code.nochebuena.dev/einherjar/contracts/logging"
	"code.nochebuena.dev/einherjar/web/server"
	"github.com/JesusGCruz/internal/auth/handler"
)

func Wire(logger logging.Logger, srv server.Server) error {
	hA := handlerA.NewAuthTest(logger)
	srv.Post("/login", hA.Login)
	return nil
}
