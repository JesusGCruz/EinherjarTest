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
	customClaims := map[string]any{
		"perms": map[string]any{
			"hola": "mundo",
		},
	}

	signer := authjwt.NewHMACSigner([]byte(os.Getenv("JWT_SECRET")))
	tokenPair, err := authjwt.IssueTokenPair(signer, "jgarr", customClaims, util.TokenConfig())
	if err != nil {
		httputil.Error(h.logger, w, r, err)
	}
	resp := map[string]string{
		"access_token":  tokenPair.AccessToken,
		"refresh_token": tokenPair.RefreshToken,
	}

	httputil.JSON(w, 200, resp)
}
