package service

import (
	"context"

	"code.nochebuena.dev/einherjar/auth/authmw"
	"code.nochebuena.dev/einherjar/contracts/security"
)

var _ authmw.IdentityEnricher = (*Enricher)(nil)

type Enricher struct {
	// users UserRepository
}

func (e *Enricher) Enrich(ctx context.Context, uid string, claims map[string]any) (security.Identity, error) {
	// Buscando en la db si existe un usuario con ese uid
	// u, err := e.users.FindByID(ctx,uid)
	// if err != nil {
	// 	return security.Identity{}, err
	// }

	// Suponiendo que sí se encontró
	// Los datos hardcodeados deberían ser los obtenidos en u
	// (uid, u.Name, u.Email)

	i := security.NewIdentity(uid, "jgarr", "jgarr@gmail.com")
	// Al parecer esta parte es innecesaria
	// ctx = security.SetInContext(ctx, i)
	return i, nil
}
