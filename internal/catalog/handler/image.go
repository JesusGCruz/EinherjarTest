package handler

import (
	"net/http"

	"code.nochebuena.dev/einherjar/contracts/logging"
	"code.nochebuena.dev/einherjar/core/valid"
	"github.com/JesusGCruz/internal/catalog/service"
)

type Image interface {
	PresignedGetObject(w http.ResponseWriter, r *http.Request)
}

type image struct {
	logger    logging.Logger
	validator valid.Validator
	svc       service.Image
}

var _ Image = (*image)(nil)

func (h *image) PresignedGetObject(w http.ResponseWriter, r *http.Request) {
	// h.svc.PresignedGetObject(r.Context(), chi.URLParam("id"))
}
