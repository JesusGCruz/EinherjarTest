package handler

import (
	"net/http"

	"code.nochebuena.dev/einherjar/contracts/logging"
	"code.nochebuena.dev/einherjar/core/valid"
	"code.nochebuena.dev/einherjar/web/httputil"
	"github.com/JesusGCruz/internal/catalog/dto"
	"github.com/JesusGCruz/internal/catalog/model"
	"github.com/JesusGCruz/internal/catalog/service"
	"github.com/go-chi/chi/v5"
)

type Image interface {
	Create(w http.ResponseWriter, r *http.Request)
}

type image struct {
	logger    logging.Logger
	validator valid.Validator
	svc       service.ImageDB
}

var _ Image = (*image)(nil)

func NewImage(logger logging.Logger, validator valid.Validator, svc service.ImageDB) Image {
	return &image{
		logger:    logger,
		validator: validator,
		svc:       svc,
	}
}

func (h *image) Create(w http.ResponseWriter, r *http.Request) {
	productID := chi.URLParam(r, "id")
	i, err := h.svc.Create(r.Context(), model.Image{ProductID: productID})
	if err != nil {
		httputil.Error(h.logger, w, r, err)
	}

	// corregir image
	httputil.JSON(w, http.StatusOK, dto.FromImage(i))
}
