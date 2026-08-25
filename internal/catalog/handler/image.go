package handler

import (
	"net/http"

	"code.nochebuena.dev/einherjar/contracts/logging"
	"code.nochebuena.dev/einherjar/core/valid"
	"code.nochebuena.dev/einherjar/core/xerrors"
	"code.nochebuena.dev/einherjar/web/httputil"
	"github.com/JesusGCruz/internal/catalog/dto"
	"github.com/JesusGCruz/internal/catalog/model"
	"github.com/JesusGCruz/internal/catalog/service"
	"github.com/go-chi/chi/v5"
)

type Image interface {
	Create(w http.ResponseWriter, r *http.Request)
	Update(w http.ResponseWriter, r *http.Request)
	Delete(w http.ResponseWriter, r *http.Request)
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

func (h *image) Create(w http.ResponseWriter, r *http.Request) {
	// Sin dto porque solo ocupamos el productID para crear la imagen.
	productID := chi.URLParam(r, "product_id")
	if productID == "" {
		httputil.Error(h.logger, w, r,
			xerrors.InvalidInput("product_id es requerido"),
		)
		return
	}

	iu, err := h.svc.Create(r.Context(), model.Image{ProductID: productID})
	if err != nil {
		httputil.Error(h.logger, w, r, err)
		return
	}

	httputil.JSON(w, http.StatusOK, dto.FromImageURL(iu))
}

func (h *image) Update(w http.ResponseWriter, r *http.Request) {
	productID := chi.URLParam(r, "product_id")
	if productID == "" {
		httputil.Error(h.logger, w, r,
			xerrors.InvalidInput("product_id es requerido"),
		)
		return
	}

	imageID := chi.URLParam(r, "image_id")
	if imageID == "" {
		httputil.Error(h.logger, w, r,
			xerrors.InvalidInput("image_id es requerido"),
		)
		return
	}

	iu, err := h.svc.Update(r.Context(), model.Image{ID: imageID, ProductID: productID})
	if err != nil {
		httputil.Error(h.logger, w, r, err)
		return
	}

	httputil.JSON(w, http.StatusOK, dto.FromImageURL(iu))
}

func (h *image) Delete(w http.ResponseWriter, r *http.Request) {
	productID := chi.URLParam(r, "product_id")
	if productID == "" {
		httputil.Error(h.logger, w, r,
			xerrors.InvalidInput("product_id es requerido"),
		)
		return
	}

	imageID := chi.URLParam(r, "image_id")
	if imageID == "" {
		httputil.Error(h.logger, w, r,
			xerrors.InvalidInput("image_id es requerido"),
		)
		return
	}

	h.svc.Delete(r.Context(), model.Image{ID: imageID, ProductID: productID})

	httputil.NoContent(w)
}
