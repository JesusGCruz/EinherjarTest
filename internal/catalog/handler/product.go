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
	svcC      service.Catalog
}

var _ Product = (*product)(nil)

func NewProduct(
	logger logging.Logger,
	validator valid.Validator,
	svcP service.Product,
	svcC service.Catalog,
) Product {
	return &product{
		logger:    logger,
		validator: validator,
		svcP:      svcP,
		svcC:      svcC,
	}
}

func (h *product) Create(w http.ResponseWriter, r *http.Request) {
	// Recibimos un dto.CreateProduct, para responder un dto.Product, así de facil.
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

	pds, err := h.svcC.List(r.Context(), page, limit)
	if err != nil {
		httputil.Error(h.logger, w, r, err)
		return
	}

	httputil.JSON(w, http.StatusOK, dto.NewProductList(pds, page))
}

func (h *product) Get(w http.ResponseWriter, r *http.Request) {
	pd, err := h.svcC.Get(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		httputil.Error(h.logger, w, r, err)
		return
	}

	httputil.JSON(w, http.StatusOK, pd)
}

// Como necesitamos el id que viene en la url no podemos usar httputil
// así que se hace todo el proceso a mano.
func (h *product) Update(w http.ResponseWriter, r *http.Request) {
	// Primero se extrae el body que viene en JSON, se decodifica siguiendo
	// las etiquetas de nuestro struct y se guarda en el mismo.
	var in dto.UpdateProduct
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		httputil.Error(h.logger, w, r, xerrors.Wrap(xerrors.ErrInvalidInput, "JSON invalido", err))
		return
	}

	// Ya que está lleno el struct, ahora se valida siguiendo tambien sus etiquetas
	// (los validate:"...").
	if err := h.validator.Struct(in); err != nil {
		httputil.Error(h.logger, w, r, err)
		return
	}

	// Si todo es correcto, extraemos el id de la url, lo guardamos junto con
	// los datos del body y se los enviamos al servicio.
	p, err := h.svcP.Update(r.Context(), in.ToModel(chi.URLParam(r, "id")))
	if err != nil {
		httputil.Error(h.logger, w, r, err)
		return
	}

	// Cuando todo fue correcto, convertimos el model que nos dió el servicio,
	// para responderlo como un dto.
	httputil.JSON(w, http.StatusOK, dto.FromProduct(p))
}

func (h *product) Delete(w http.ResponseWriter, r *http.Request) {
	// Hacemos lo mismo de obtener el id de la url, como en Get.
	if err := h.svcP.Delete(r.Context(), chi.URLParam(r, "id")); err != nil {
		httputil.Error(h.logger, w, r, err)
		return
	}
	// Pero ahora nuestra respuesta no lleva body, por lo que es un 204,
	// solo decimos que SÍ se hizo lo pedido.
	httputil.NoContent(w)
}
