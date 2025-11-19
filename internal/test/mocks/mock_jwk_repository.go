package mocks

import (
	"context"

	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/interfaces"
	"gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/v2/gen/auth"
)

type jwkRepository struct {
	interfaces.JwkRepository
}

func NewJwkRepository() interfaces.JwkRepository {
	return &jwkRepository{}
}

func (r *jwkRepository) SaveJwk(context.Context, *auth.JWK) error {
	return nil
}

func (r *jwkRepository) GetJwkSet(context.Context) ([]*auth.JWK, error) {
	return []*auth.JWK{
		{
			Kty:       "RSA",
			N:         "",
			E:         "",
			Alg:       "RS256",
			Kid:       "",
			PublicKey: "",
		},
	}, nil
}
