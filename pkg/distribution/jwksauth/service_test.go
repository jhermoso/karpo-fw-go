package jwksauth_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jhermoso/karpo-fw-go/pkg/application/authz"
	"github.com/jhermoso/karpo-fw-go/pkg/distribution/jwksauth"
	"github.com/jhermoso/karpo-fw-go/pkg/domain"
)

var svcID = domain.MustParseUUID("0190a6c2-0000-7000-8000-000000000001")

func serviceConfig() jwksauth.ServiceConfig {
	return jwksauth.ServiceConfig{TokenSubject: "service-account-1", Subject: svcID, Name: "mcp-client"}
}

func TestServiceAuthenticator_ServiceToken(t *testing.T) {
	keys(t)
	setClock(t)
	v := verifier(t, newJWKS(t, jwkOf("a", &keyA.PublicKey, nil)))
	a, err := jwksauth.NewServiceAuthenticator(v.Verify, serviceConfig())
	if err != nil {
		t.Fatal(err)
	}
	token := sign(keyA, rs256("a"), with(goodClaims(), map[string]any{"sub": "service-account-1"}))
	p, err := a.Authenticate(context.Background(), "Bearer "+token)
	if err != nil {
		t.Fatal(err)
	}
	want := authz.Principal{Subject: svcID, Name: "mcp-client", Kind: authz.Service}
	if p.Subject != want.Subject || p.Name != want.Name || p.Kind != want.Kind || p.Claims != nil || !p.PartyID.IsZero() {
		t.Fatalf("principal %+v, want %+v", p, want)
	}
	if !p.Complete() {
		t.Error("the service principal is not complete")
	}
}

func TestServiceAuthenticator_OtherSubjectIsRejected(t *testing.T) {
	keys(t)
	setClock(t)
	v := verifier(t, newJWKS(t, jwkOf("a", &keyA.PublicKey, nil)))
	a, err := jwksauth.NewServiceAuthenticator(v.Verify, serviceConfig())
	if err != nil {
		t.Fatal(err)
	}
	// Un token válido del mismo emisor y audiencia, pero de una persona o de otro cliente.
	for _, sub := range []string{"user-1", "service-account-10", "Service-Account-1", "service-account-1 ", " service-account-1"} {
		token := sign(keyA, rs256("a"), with(goodClaims(), map[string]any{"sub": sub}))
		p, err := a.Authenticate(context.Background(), token)
		wantInvalid(t, sub, err)
		if !p.Subject.IsZero() || p.Name != "" || p.Kind != "" {
			t.Errorf("%q: got principal %+v", sub, p)
		}
	}
}

func TestServiceAuthenticator_VerifierErrorsPassThrough(t *testing.T) {
	keys(t)
	setClock(t)
	j := newJWKS(t)
	j.raw(500, "down")
	v := verifier(t, j)
	a, err := jwksauth.NewServiceAuthenticator(v.Verify, serviceConfig())
	if err != nil {
		t.Fatal(err)
	}
	// Sin token: ErrNoCredentials, tal cual.
	if _, err := a.Authenticate(context.Background(), ""); !errors.Is(err, authz.ErrNoCredentials) {
		t.Errorf("no token: %v", err)
	}
	// Token mal formado: ErrInvalidCredentials.
	_, err = a.Authenticate(context.Background(), "x.y")
	wantInvalid(t, "malformed", err)
	// Claves que no se pueden leer: ErrUnavailable (503), nunca un 401.
	token := sign(keyA, rs256("a"), with(goodClaims(), map[string]any{"sub": "service-account-1"}))
	_, err = a.Authenticate(context.Background(), token)
	wantUnavailable(t, "jwks down", err)

	// El error se devuelve el mismo, sin envolver.
	sentinel := errors.New("sentinel")
	a, _ = jwksauth.NewServiceAuthenticator(func(context.Context, string) (jwksauth.Identity, error) {
		return jwksauth.Identity{}, sentinel
	}, serviceConfig())
	if _, err := a.Authenticate(context.Background(), "t"); err != sentinel {
		t.Errorf("got %v, want the verifier error itself", err)
	}
}

func TestNewServiceAuthenticator_Config(t *testing.T) {
	verify := func(context.Context, string) (jwksauth.Identity, error) { return jwksauth.Identity{}, nil }
	cases := map[string]func(*jwksauth.ServiceConfig){
		"empty token subject":  func(c *jwksauth.ServiceConfig) { c.TokenSubject = "" },
		"blank token subject":  func(c *jwksauth.ServiceConfig) { c.TokenSubject = "  " },
		"padded token subject": func(c *jwksauth.ServiceConfig) { c.TokenSubject = " service-account-1" },
		"zero subject":         func(c *jwksauth.ServiceConfig) { c.Subject = domain.UUID{} },
		"empty name":           func(c *jwksauth.ServiceConfig) { c.Name = " " },
		"padded name":          func(c *jwksauth.ServiceConfig) { c.Name = "mcp-client " },
	}
	for name, change := range cases {
		cfg := serviceConfig()
		change(&cfg)
		if a, err := jwksauth.NewServiceAuthenticator(verify, cfg); err == nil || a != nil {
			t.Errorf("%s: got %v, %v; want an error", name, a, err)
		}
	}
	if _, err := jwksauth.NewServiceAuthenticator(nil, serviceConfig()); err == nil {
		t.Error("nil verifier: want an error")
	}
	if _, err := jwksauth.NewServiceAuthenticator(verify, serviceConfig()); err != nil {
		t.Errorf("good config: %v", err)
	}
}
