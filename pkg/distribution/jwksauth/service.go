package jwksauth

import (
	"context"
	"errors"
	"strings"

	"github.com/jhermoso/karpo-fw-go/pkg/application/authz"
	"github.com/jhermoso/karpo-fw-go/pkg/domain"
)

// VerifyFunc verifica un token como Verifier.Verify; la implementación habitual es v.Verify. Tiene
// que aceptar un solo emisor: ServiceAuthenticator compara el sujeto, no el emisor.
type VerifyFunc func(ctx context.Context, token string) (Identity, error)

// ServiceConfig configura un ServiceAuthenticator. Todos los campos son obligatorios.
type ServiceConfig struct {
	// TokenSubject es el sujeto ("sub") que tienen que traer los tokens del servicio: el de la cuenta
	// de servicio de su cliente en el servidor de autorización. Se compara tal cual, byte a byte.
	TokenSubject string
	// Subject y Name son los del principal de servicio que se devuelve, los mismos con los que el
	// resolutor lo conoce (authorization.Options.ServicePrincipals).
	Subject domain.UUID
	Name    string
}

// ServiceAuthenticator es un authz.Authenticator que asocia los tokens de una cuenta de servicio
// del emisor a un principal de servicio fijo. Los permisos no son suyos: los da el resolutor.
type ServiceAuthenticator struct {
	verify VerifyFunc
	cfg    ServiceConfig
}

var _ authz.Authenticator = (*ServiceAuthenticator)(nil)

// NewServiceAuthenticator valida la configuración. TokenSubject es obligatorio: el mismo emisor
// firma también los tokens de las personas, y sin él cualquiera de ellos se convertiría en el
// principal de servicio. No hay forma de aceptar cualquier sujeto.
func NewServiceAuthenticator(verify VerifyFunc, cfg ServiceConfig) (*ServiceAuthenticator, error) {
	switch {
	case verify == nil:
		return nil, errors.New("jwksauth: service authenticator needs a verifier")
	case cfg.TokenSubject == "" || strings.TrimSpace(cfg.TokenSubject) != cfg.TokenSubject:
		return nil, errors.New("jwksauth: service authenticator needs the exact token subject of the service account")
	case cfg.Subject.IsZero():
		return nil, errors.New("jwksauth: service authenticator needs the principal subject")
	case cfg.Name == "" || strings.TrimSpace(cfg.Name) != cfg.Name:
		return nil, errors.New("jwksauth: service authenticator needs the principal name, without surrounding spaces")
	}
	return &ServiceAuthenticator{verify: verify, cfg: cfg}, nil
}

// Authenticate implementa authz.Authenticator. Si el verificador falla, devuelve su error tal cual
// (401 o 503 con distribution.Authorize). Un token válido de otro sujeto es
// authz.ErrInvalidCredentials. Si no, el principal de servicio configurado.
func (a *ServiceAuthenticator) Authenticate(ctx context.Context, credentials string) (authz.Principal, error) {
	id, err := a.verify(ctx, credentials)
	if err != nil {
		return authz.Principal{}, err
	}
	if id.Subject != a.cfg.TokenSubject {
		return authz.Principal{}, invalid("subject is not the service account")
	}
	return authz.Principal{Subject: a.cfg.Subject, Name: a.cfg.Name, Kind: authz.Service}, nil
}
