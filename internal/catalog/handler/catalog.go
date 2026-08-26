package handler

import (
	"net/http"

	"code.nochebuena.dev/einherjar/contracts/logging"
	"code.nochebuena.dev/einherjar/core/valid"
	"code.nochebuena.dev/einherjar/web/httputil"
	"github.com/JesusGCruz/internal/catalog/dto"
	"github.com/JesusGCruz/internal/catalog/service"
	"github.com/JesusGCruz/internal/catalog/util"
	"github.com/go-chi/chi/v5"
)

type Catalog interface {
	List(w http.ResponseWriter, r *http.Request)
	Get(w http.ResponseWriter, r *http.Request)
}

type catalog struct {
	logger    logging.Logger
	validator valid.Validator
	svc       service.Catalog
}

var _ Catalog = (*catalog)(nil)

func NewCatalog(
	logger logging.Logger,
	validator valid.Validator,
	svc service.Catalog,
) Catalog {
	return &catalog{
		logger:    logger,
		validator: validator,
		svc:       svc,
	}
}

func (h *catalog) List(w http.ResponseWriter, r *http.Request) {
	pageStr := r.URL.Query().Get("page")
	if pageStr == "" {
		pageStr = "1"
	}
	page, err := util.ParseInt(pageStr)
	if err != nil {
		httputil.Error(h.logger, w, r, err)
		return
	}

	limitStr := r.URL.Query().Get("limit")
	if limitStr == "" {
		limitStr = "10"
	}
	limit, err := util.ParseInt(limitStr)
	if err != nil {
		httputil.Error(h.logger, w, r, err)
		return
	}

	pds, err := h.svc.List(r.Context(), page, limit)
	if err != nil {
		httputil.Error(h.logger, w, r, err)
		return
	}

	httputil.JSON(w, http.StatusOK, dto.NewProductList(pds, page))
}

func (h *catalog) Get(w http.ResponseWriter, r *http.Request) {
	pd, err := h.svc.Get(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		httputil.Error(h.logger, w, r, err)
		return
	}

	httputil.JSON(w, http.StatusOK, pd)
}
