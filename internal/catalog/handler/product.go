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
}

var _ Product = (*product)(nil)

func NewProduct(logger logging.Logger, validator valid.Validator, svcP service.Product) Product {
	return &product{logger: logger, validator: validator, svcP: svcP}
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

	// Valores predeterminados en caso de que sean omitidos de la url:
	pageStr := r.URL.Query().Get("page")
	if pageStr == "" {
		// si no se incluye la page, se mostrara la primera.
		pageStr = "1"
	}

	limitStr := r.URL.Query().Get("limit")
	if limitStr == "" {
		// si no se incluye el limit, se mostraran 10 datos.
		limitStr = "10"
	}

	// Una vez que ya tenemos los valores de page y limit los convertimos a número.
	// En caso de que sean otra cosa (como un caracter) devolvemos el error (que es un xerrors).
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

	// Con todos los datos validos ya podemos pasarle los datos al service.
	ps, err := h.svcP.List(r.Context(), page, limit)
	if err != nil {
		httputil.Error(h.logger, w, r, err)
		return
	}
	_ = ps
	// Para que, si todo salió bien, respondamos un dto.ProductsList.
	// dto.FromProducts se encarga de convertir nuestros models a dtos, además le agrega la pagina.
	// httputil.JSON(w, http.StatusOK, dto.FromProducts(ps, page))
}

func (h *product) Get(w http.ResponseWriter, r *http.Request) {
	// Obtenemos el id que viene como parametro en la url (/{id})
	p, err := h.svcP.Get(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		httputil.Error(h.logger, w, r, err)
		return
	}

	httputil.JSON(w, http.StatusOK, dto.FromProduct(p))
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
