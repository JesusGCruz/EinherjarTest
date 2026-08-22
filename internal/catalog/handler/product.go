package handler

import (
	"context"
	"encoding/json"
	"net/http"

	"code.nochebuena.dev/einherjar/contracts/logging"
	"code.nochebuena.dev/einherjar/core/valid"
	"code.nochebuena.dev/einherjar/core/xerrors"
	"code.nochebuena.dev/einherjar/web/httputil"
	"github.com/JesusGCruz/internal/catalog/dto"
	"github.com/JesusGCruz/internal/catalog/service"
	"github.com/JesusGCruz/internal/catalog/util"
	"github.com/go-chi/chi/v5"
)

type Product interface {
	Create(w http.ResponseWriter, r *http.Request)
	List(w http.ResponseWriter, r *http.Request)
	Get(w http.ResponseWriter, r *http.Request)
	Update(w http.ResponseWriter, r *http.Request)
	Delete(w http.ResponseWriter, r *http.Request)
}

type product struct {
	logger    logging.Logger
	validator valid.Validator
	svcP      service.Product
	svcI      service.Image
}

var _ Product = (*product)(nil)

func NewProduct(logger logging.Logger, validator valid.Validator, svcP service.Product, svcI service.Image) Product {
	return &product{logger: logger, validator: validator, svcP: svcP, svcI: svcI}
}

func (h *product) Create(w http.ResponseWriter, r *http.Request) {
	httputil.Handle(h.validator, h.logger, func(ctx context.Context, req dto.CreateProduct) (dto.Product, error) {
		p, err := h.svcP.Create(ctx, req.ToModel())
		if err != nil {
			return dto.Product{}, err
		}
		return dto.FromProduct(p), nil
	})(w, r)
}

func (h *product) List(w http.ResponseWriter, r *http.Request) {
	pageStr := r.URL.Query().Get("page")
	if pageStr == "" {
		pageStr = "1"
	}

	limitStr := r.URL.Query().Get("limit")
	if limitStr == "" {
		limitStr = "10"
	}

	page, err := util.ParseInt(pageStr)
	if err != nil {
		httputil.Error(h.logger, w, r, err)
		return
	}

	limit, err := util.ParseInt(limitStr)
	if err != nil {
		httputil.Error(h.logger, w, r, err)
		return
	}

	ps, err := h.svcP.List(r.Context(), page, limit)
	if err != nil {
		httputil.Error(h.logger, w, r, err)
		return
	}

	urls, err := h.svcI.PresignedListObjects(r.Context(), dto.IDsFromProducts(ps))
	if err != nil {
		httputil.Error(h.logger, w, r, err)
		return
	}
	httputil.JSON(w, http.StatusOK, dto.ToProductList(ps, urls, int(page)))

}

func (h *product) Get(w http.ResponseWriter, r *http.Request) {
	p, err := h.svcP.Get(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		httputil.Error(h.logger, w, r, err)
		return
	}

	u, err := h.svcI.PresignedGetObject(r.Context(), p.Image.ID)
	if err != nil {
		httputil.Error(h.logger, w, r, err)
		return
	}

	httputil.JSON(w, http.StatusOK, dto.FromProductAndURL(p, u))
	// httputil.JSON(w, http.StatusOK, dto.FromProduct(p))
}

func (h *product) Update(w http.ResponseWriter, r *http.Request) {
	var in dto.UpdateProduct
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		httputil.Error(h.logger, w, r, xerrors.Wrap(xerrors.ErrInvalidInput, "JSON invalido", err))
		return
	}

	if err := h.validator.Struct(in); err != nil {
		httputil.Error(h.logger, w, r, err)
		return
	}

	p, err := h.svcP.Update(r.Context(), in.ToModel(chi.URLParam(r, "id")))
	if err != nil {
		httputil.Error(h.logger, w, r, err)
		return
	}

	httputil.JSON(w, http.StatusOK, dto.FromProduct(p))
}

func (h *product) Delete(w http.ResponseWriter, r *http.Request) {
	if err := h.svcP.Delete(r.Context(), chi.URLParam(r, "id")); err != nil {
		httputil.Error(h.logger, w, r, err)
		return
	}
	httputil.NoContent(w)
}
