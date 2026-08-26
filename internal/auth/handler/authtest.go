package handlerA

import (
	"net/http"
	"os"

	authjwt "code.nochebuena.dev/einherjar/auth-jwt"
	"code.nochebuena.dev/einherjar/contracts/logging"
	"code.nochebuena.dev/einherjar/web/httputil"
	"github.com/JesusGCruz/internal/auth/util"
)

type AuthTest interface {
	Login(w http.ResponseWriter, r *http.Request)
}

type authTest struct {
	logger logging.Logger
}

var _ AuthTest = (*authTest)(nil)

func NewAuthTest(logger logging.Logger) AuthTest {
	return &authTest{logger: logger}
}

func (h *authTest) Login(w http.ResponseWriter, r *http.Request) {
	// Los claims es lo que está dentro del token, como el contenido
	// puedes poner datos que ocupes, como usuario o permisos que tiene
	customClaims := map[string]any{
		"perms": map[string]any{
			"hola": "mundo",
			"aqui": "pones el contenido personalizado que quieras dentro del token",
		},
	}

	// El signer es la "llave secreta" para encriptar el jwt
	signer := authjwt.NewHMACSigner([]byte(os.Getenv("a-string-secret-at-least-256-bits-long")))
	// aquí creas el token y le das un propietario (yo lo puse a pelo)
	tokenPair, err := authjwt.IssueTokenPair(signer, "jgarr", customClaims, util.TokenConfig())
	if err != nil {
		httputil.Error(h.logger, w, r, err)
	}
	// El tokenPair te regresa 2 cosas, el token normal que es el access
	// y uno para cuando se te caduque el token, para pedir una renovación
	resp := map[string]string{
		"access_token":  tokenPair.AccessToken,
		"refresh_token": tokenPair.RefreshToken,
	}

	httputil.JSON(w, 200, resp)
}
