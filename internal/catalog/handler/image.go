package handler

import (
	"net/http"

	"code.nochebuena.dev/einherjar/contracts/logging"
	"code.nochebuena.dev/einherjar/core/valid"
	"code.nochebuena.dev/einherjar/web/httputil"
	"github.com/JesusGCruz/internal/catalog/dto"
	"github.com/JesusGCruz/internal/catalog/service"
	"github.com/go-chi/chi/v5"
)

type Image interface {
	PutObject(w http.ResponseWriter, r *http.Request)
}

type image struct {
	logger    logging.Logger
	validator valid.Validator
	svc       service.Image
}

var _ Image = (*image)(nil)

func NewImage(logger logging.Logger, validator valid.Validator, svc service.Image) Image {
	return &image{
		logger:    logger,
		validator: validator,
		svc:       svc,
	}
}

func (h *image) PutObject(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	h.logger.Info("id request", "id", id)
	u, err := h.svc.PresignedPutObject(r.Context(), id)
	if err != nil {
		httputil.Error(h.logger, w, r, err)
		return
	}

	httputil.JSON(w, http.StatusOK, dto.PutImage{ID: id, UploadURL: u})
}
