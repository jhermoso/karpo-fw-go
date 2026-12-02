package distribution_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jhermoso/karpo-fw-go/pkg/application"
	"github.com/jhermoso/karpo-fw-go/pkg/application/authorization"
	"github.com/jhermoso/karpo-fw-go/pkg/application/authz"
	"github.com/jhermoso/karpo-fw-go/pkg/application/pipeline"
	"github.com/jhermoso/karpo-fw-go/pkg/distribution"
	"github.com/jhermoso/karpo-fw-go/pkg/distribution/jwtauth"
	"github.com/jhermoso/karpo-fw-go/pkg/domain"
	"github.com/jhermoso/karpo-fw-go/pkg/log"
)

// TestAuthorize_EndToEnd conecta la autenticación JWT, el resolvedor genérico, el middleware HTTP
// y un caso de uso protegido por pipeline.RequirePermission, y comprueba cada resultado del contrato v1.
func TestAuthorize_EndToEnd(t *testing.T) {
	jwt, _ := jwtauth.New(jwtauth.Config{Secret: []byte("test-secret")})
	dir := authorization.NewMemoryDirectory()
	orgA, orgB := domain.NewUUID(), domain.NewUUID()
	ana, anaParty, luis, ghost := domain.NewUUID(), domain.NewUUID(), domain.NewUUID(), domain.NewUUID()
	dir.Put(ana, authz.Subject{Active: true, Permissions: []authz.Permission{"Parties.Party.Create"},
		Grants: []authz.Grant{{OrganizationID: orgA, Level: authz.Full}, {OrganizationID: orgB, Level: authz.ReadOnly}}})
	dir.Put(luis, authz.Subject{Active: true, Permissions: []authz.Permission{"Parties.Party.Read"}})
	resolver := authorization.NewResolver(dir, authorization.Options{})

	type cmd struct{ Org domain.UUID }
	var seenActor string
	create := pipeline.RequirePermission[cmd, string]("Parties.Party.Create")(
		application.HandlerFunc[cmd, string](func(ctx context.Context, c cmd) (string, error) {
			if err := authz.RequireWrite(ctx, c.Org); err != nil {
				return "", err
			}
			seenActor = application.ActorFrom(ctx).Name
			return "created", nil
		}))
	mux := http.NewServeMux()
	mux.HandleFunc("POST /parties", func(w http.ResponseWriter, r *http.Request) {
		org, _ := domain.ParseUUID(r.URL.Query().Get("org"))
		res, err := create.Handle(r.Context(), cmd{Org: org})
		distribution.Respond(w, r, res, err, http.StatusCreated)
	})
	srv := httptest.NewServer(distribution.Chain(mux, distribution.Correlation(), distribution.Authorize(jwt, resolver)))
	defer srv.Close()

	token := func(sub, party domain.UUID, name string) string {
		c := jwtauth.Claims{Subject: sub.String(), Username: name, ExpiresAt: domain.Now().Add(time.Hour).Unix()}
		if !party.IsZero() {
			c.PartyID = party.String()
		}
		s, _ := jwt.Issue(c)
		return "Bearer " + s
	}
	call := func(auth, scope string, org domain.UUID) *http.Response {
		req, _ := http.NewRequest("POST", srv.URL+"/parties?org="+org.String(), nil)
		if auth != "" {
			req.Header.Set("Authorization", auth)
		}
		if scope != "" {
			req.Header.Set(distribution.OrganizationScopeHeader, scope)
		}
		// Authorize debe ignorar una cabecera de actor aportada por el cliente.
		req.Header.Set(distribution.ActorNameHeader, "Mallory")
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res
	}

	cases := []struct {
		name   string
		auth   string
		scope  string
		org    domain.UUID
		status int
	}{
		{"no token", "", "", orgA, http.StatusUnauthorized},
		{"bad token", "Bearer x.y.z", "", orgA, http.StatusUnauthorized},
		{"incomplete principal", token(ana, domain.UUID{}, "ana"), "", orgA, http.StatusUnauthorized},
		{"unknown subject", token(ghost, anaParty, "ghost"), "", orgA, http.StatusForbidden},
		{"invalid scope header", token(ana, anaParty, "ana"), "not-a-uuid", orgA, http.StatusBadRequest},
		{"missing permission", token(luis, domain.NewUUID(), "luis"), "", orgA, http.StatusForbidden},
		{"read-only organization", token(ana, anaParty, "ana"), "", orgB, http.StatusForbidden},
		{"full grant outside requested scope", token(ana, anaParty, "ana"), orgB.String(), orgA, http.StatusForbidden},
		{"allowed", token(ana, anaParty, "ana"), orgA.String() + ", " + orgB.String(), orgA, http.StatusCreated},
	}
	for _, tc := range cases {
		res := call(tc.auth, tc.scope, tc.org)
		if res.StatusCode != tc.status {
			t.Errorf("%s: status %d, want %d", tc.name, res.StatusCode, tc.status)
		}
		if tc.status == http.StatusUnauthorized && res.Header.Get("WWW-Authenticate") != "Bearer" {
			t.Errorf("%s: missing WWW-Authenticate", tc.name)
		}
	}
	if seenActor != "ana" {
		t.Fatalf("the actor must come from the resolved context, got %q", seenActor)
	}

	dir.FailWith(errors.New("security database down"))
	res := call(token(ana, anaParty, "ana"), "", orgA)
	if res.StatusCode != http.StatusServiceUnavailable || res.Header.Get("Retry-After") != "5" {
		t.Fatalf("indeterminate must be 503 + Retry-After: %d %q", res.StatusCode, res.Header.Get("Retry-After"))
	}
}

func TestRequirePermission_HTTP(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	h := distribution.RequirePermission("Ops.Cache.Flush", ok)
	c, _ := authz.NewContext(authz.Context{Subject: domain.NewUUID(), SubjectName: "svc", Kind: authz.Service,
		Permissions: []authz.Permission{"Ops.Cache.Flush"}})
	for _, tc := range []struct {
		ctx    context.Context
		status int
	}{{context.Background(), http.StatusUnauthorized}, {authz.WithContext(context.Background(), c), http.StatusNoContent}} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("POST", "/", nil).WithContext(tc.ctx))
		if rec.Code != tc.status {
			t.Errorf("status %d, want %d", rec.Code, tc.status)
		}
	}
}

type authnFunc func(context.Context, string) (authz.Principal, error)

func (f authnFunc) Authenticate(ctx context.Context, credentials string) (authz.Principal, error) {
	return f(ctx, credentials)
}

type errorLines struct{ errors []string }

func (l *errorLines) Debug(string, ...any) {}
func (l *errorLines) Info(string, ...any)  {}
func (l *errorLines) Warn(string, ...any)  {}
func (l *errorLines) Error(_ string, args ...any) {
	for i := 0; i+1 < len(args); i += 2 {
		if args[i] == distribution.FieldError {
			l.errors = append(l.errors, args[i+1].(string))
		}
	}
}
func (l *errorLines) With(...any) log.Logger                 { return l }
func (l *errorLines) WithContext(context.Context) log.Logger { return l }

// Un fallo del autenticador que no es de credenciales (su fuente de claves o de usuarios no
// responde) es 503 con Retry-After y sin desafío; uno de credenciales sigue siendo 401 con desafío.
func TestAuthorize_AuthenticatorFailure(t *testing.T) {
	resolver := authorization.NewResolver(authorization.NewMemoryDirectory(), authorization.Options{})
	down := errors.New("signing keys unavailable: connection refused")
	cases := []struct {
		name      string
		err       error
		opts      []distribution.AuthorizeOption
		status    int
		challenge string
		retry     string
	}{
		{"source down", down, nil, http.StatusServiceUnavailable, "", "5"},
		{"source down, wrapped", fmt.Errorf("verify: %w", down), nil, http.StatusServiceUnavailable, "", "5"},
		{"source down, with challenge", down, []distribution.AuthorizeOption{distribution.WithChallenge(`Bearer resource_metadata="https://x/m"`)}, http.StatusServiceUnavailable, "", "5"},
		{"no credentials", authz.ErrNoCredentials, nil, http.StatusUnauthorized, "Bearer", ""},
		{"invalid credentials", fmt.Errorf("%w: expired", authz.ErrInvalidCredentials), nil, http.StatusUnauthorized, "Bearer", ""},
		{"invalid credentials, with challenge", authz.ErrInvalidCredentials,
			[]distribution.AuthorizeOption{distribution.WithChallenge(`Bearer resource_metadata="https://x/m"`)},
			http.StatusUnauthorized, `Bearer resource_metadata="https://x/m"`, ""},
		{"empty challenge keeps the default", authz.ErrInvalidCredentials,
			[]distribution.AuthorizeOption{distribution.WithChallenge("")}, http.StatusUnauthorized, "Bearer", ""},
	}
	for _, tc := range cases {
		authn := authnFunc(func(context.Context, string) (authz.Principal, error) { return authz.Principal{}, tc.err })
		reached := false
		next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { reached = true })
		logger := &errorLines{}
		h := distribution.Chain(next, distribution.Observe(logger, nil, nil), distribution.Authorize(authn, resolver, tc.opts...))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
		if rec.Code != tc.status || rec.Header().Get("WWW-Authenticate") != tc.challenge || rec.Header().Get("Retry-After") != tc.retry || reached {
			t.Errorf("%s: status %d, WWW-Authenticate %q, Retry-After %q, reached %v", tc.name, rec.Code,
				rec.Header().Get("WWW-Authenticate"), rec.Header().Get("Retry-After"), reached)
		}
		if tc.status != http.StatusServiceUnavailable {
			continue
		}
		// Mismo cuerpo que la autorización indeterminada, sin la causa; la causa queda en el log.
		var p distribution.ProblemDetails
		if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil || p.Status != 503 || p.Detail != "authorization could not be determined" {
			t.Errorf("%s: body %s", tc.name, rec.Body)
		}
		if strings.Contains(rec.Body.String(), "connection refused") {
			t.Errorf("%s: the cause leaked: %s", tc.name, rec.Body)
		}
		if len(logger.errors) != 1 || !strings.Contains(logger.errors[0], "connection refused") {
			t.Errorf("%s: the cause must be recorded for Observe, got %v", tc.name, logger.errors)
		}
	}
}

// El desafío de WithChallenge vale también para un principal que el resolvedor rechaza como no autenticado.
func TestAuthorize_ChallengeOnResolverUnauthorized(t *testing.T) {
	authn := authnFunc(func(context.Context, string) (authz.Principal, error) { return authz.Principal{}, nil })
	resolver := authorization.NewResolver(authorization.NewMemoryDirectory(), authorization.Options{})
	h := distribution.Authorize(authn, resolver, distribution.WithChallenge("Bearer x"))(http.NotFoundHandler())
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != http.StatusUnauthorized || rec.Header().Get("WWW-Authenticate") != "Bearer x" {
		t.Fatalf("status %d, WWW-Authenticate %q", rec.Code, rec.Header().Get("WWW-Authenticate"))
	}
}

// WithoutObservation: lo que se sirve con ese contexto no cambia lo que Observe anota de la petición exterior.
func TestWithoutObservation(t *testing.T) {
	inner := http.NewServeMux()
	inner.HandleFunc("GET /inner/{id}", func(w http.ResponseWriter, r *http.Request) {
		distribution.WriteError(w, r, errors.New("inner failure"))
	})
	var correlation string
	outer := http.NewServeMux()
	outer.HandleFunc("POST /outer", func(w http.ResponseWriter, r *http.Request) {
		ctx := distribution.WithoutObservation(r.Context())
		correlation = application.CorrelationID(ctx)
		req := httptest.NewRequest("GET", "/inner/1", nil).WithContext(ctx)
		inner.ServeHTTP(httptest.NewRecorder(), req)
		distribution.WriteJSON(w, http.StatusInternalServerError, map[string]string{"x": "y"})
	})
	logger := &errorLines{}
	h := distribution.Chain(outer, distribution.Correlation(), distribution.Observe(logger, nil, nil, distribution.ObserveRoutes(outer)))
	req := httptest.NewRequest("POST", "/outer", nil)
	req.Header.Set(distribution.CorrelationHeader, "corr-1")
	h.ServeHTTP(httptest.NewRecorder(), req)
	if correlation != "corr-1" {
		t.Errorf("the context must keep the rest: correlation %q", correlation)
	}
	if len(logger.errors) != 1 || strings.Contains(logger.errors[0], "inner failure") {
		t.Fatalf("the inner error reached the outer record: %v", logger.errors)
	}
}
