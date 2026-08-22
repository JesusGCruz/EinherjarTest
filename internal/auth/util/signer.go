package util

import (
	"time"

	authjwt "code.nochebuena.dev/einherjar/auth-jwt"
)

func TokenConfig() authjwt.TokenConfig {
	return authjwt.TokenConfig{
		AccessTTL:  15 * time.Minute,
		RefreshTTL: 7 * 24 * time.Hour,
		Issuer:     "test-app",
	}
}
