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
	svcDB     service.ImageDB
	svcSM     service.ImageSM
}

var _ Image = (*image)(nil)

func NewImage(logger logging.Logger, validator valid.Validator, svcDB service.ImageDB, svcSM service.ImageSM) Image {
	return &image{
		logger:    logger,
		validator: validator,
		svcDB:     svcDB,
		svcSM:     svcSM,
	}
}

func (h *image) Create(w http.ResponseWriter, r *http.Request) {
	productID := chi.URLParam(r, "id")
	i, err := h.svcDB.Create(r.Context(), model.Image{ProductID: productID})
	if err != nil {
		h.logger.Info("Error de db")
		httputil.Error(h.logger, w, r, err)
		return
	}
	
	u, err := h.svcSM.PresignedPutObject(r.Context(), i.ObjectKey)
	if err != nil {
		h.logger.Info("Error de minio")
		httputil.Error(h.logger, w, r, err)
		return
	}

	httputil.JSON(w, http.StatusOK, dto.FromImageAndURL(i, u))
}
