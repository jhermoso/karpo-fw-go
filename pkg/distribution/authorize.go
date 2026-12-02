package distribution

import (
	"errors"
	"net/http"
	"strings"

	"github.com/jhermoso/karpo-fw-go/pkg/application"
	"github.com/jhermoso/karpo-fw-go/pkg/application/authz"
	"github.com/jhermoso/karpo-fw-go/pkg/domain"
)

// OrganizationScopeHeader lleva las organizaciones con las que quiere trabajar quien llama
// (UUID separados por comas); el ámbito efectivo es su intersección con las concesiones.
const OrganizationScopeHeader = "X-Organization-Scope"

// RetryAfterIndeterminate es el Retry-After (segundos) que se envía cuando la autorización es indeterminada.
const RetryAfterIndeterminate = "5"

// AuthorizeOption configura Authorize.
type AuthorizeOption func(*authorizeConfig)

type authorizeConfig struct{ challenge string }

// WithChallenge fija el valor completo de la cabecera WWW-Authenticate de los 401. Sin ella es
// "Bearer" a secas. Un servidor de recursos OAuth pone aquí el desafío que apunta a sus metadatos
// (RFC 9728): Bearer resource_metadata="https://…". Un valor vacío deja el desafío por omisión.
func WithChallenge(value string) AuthorizeOption {
	return func(c *authorizeConfig) {
		if value != "" {
			c.challenge = value
		}
	}
}

// Authorize autentica el token bearer y resuelve el contexto de autorización una vez por
// petición (contrato v1), antes de los endpoints:
//
//   - X-Organization-Scope no válido -> 400
//   - credenciales ausentes o no válidas, o principal incompleto -> 401 con WWW-Authenticate
//     (Bearer, o el valor de WithChallenge)
//   - el autenticador falla por otro motivo (su fuente de claves o de usuarios no responde) ->
//     503 con Retry-After: 5 y sin WWW-Authenticate: una caída nunca se disfraza de token erróneo
//   - Deny -> 403; Indeterminate -> 503 con Retry-After: 5 (falla cerrado)
//   - Allow -> authz.WithContext más application.WithActor, de modo que la auditoría sella el
//     sujeto resuelto y nunca una identidad aportada por el cliente.
//
// Sustituye a TenantActorContext en las API autenticadas; no hay alternativa Legacy.
func Authorize(authn authz.Authenticator, resolver authz.Resolver, opts ...AuthorizeOption) Middleware {
	cfg := authorizeConfig{challenge: "Bearer"}
	for _, opt := range opts {
		opt(&cfg)
	}
	unauthorized := func(w http.ResponseWriter, r *http.Request, err error) {
		w.Header().Set("WWW-Authenticate", cfg.challenge)
		WriteError(w, r, err)
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			requested, err := parseScope(r.Header.Get(OrganizationScopeHeader))
			if err != nil {
				WriteJSON(w, http.StatusBadRequest, ProblemDetails{Status: http.StatusBadRequest,
					Title: "Invalid Organization Scope", Detail: "X-Organization-Scope must hold organization identifiers"})
				return
			}
			credentials := r.Header.Get("Authorization")
			p, err := authn.Authenticate(ctx, credentials)
			if err != nil {
				if errors.Is(err, domain.ErrUnauthorized) {
					unauthorized(w, r, err)
				} else {
					unavailable(w, r, err)
				}
				return
			}
			res := resolver.Resolve(ctx, p, authz.Request{Credentials: credentials,
				RequestedOrganizations: requested, CorrelationID: application.CorrelationID(ctx)})
			if res.Outcome == authz.Allow && res.Context == nil {
				res = authz.Undetermined("allow-without-context")
			}
			if err := res.Err(); err != nil {
				switch {
				case errors.Is(err, domain.ErrUnauthorized):
					unauthorized(w, r, err)
				case errors.Is(err, authz.ErrIndeterminate):
					unavailable(w, r, nil)
				default:
					WriteError(w, r, err)
				}
				return
			}
			ctx = authz.WithContext(ctx, res.Context)
			ctx = application.WithActor(ctx, res.Context.Actor())
			noteActor(ctx)
			if ch := r.Header.Get(ChannelHeader); ch != "" {
				ctx = application.WithChannel(ctx, ch)
			}
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequirePermission protege un endpoint con un permiso (la política RequirePermission de C#).
// Es preferible pipeline.RequirePermission en el caso de uso, que protege también las entradas
// que no son HTTP; ésta es para endpoints sin manejador.
func RequirePermission(p authz.Permission, next http.Handler) http.Handler {
	p = authz.MustPermission(string(p))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := authz.Require(r.Context(), p); err != nil {
			WriteError(w, r, err)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// unavailable contesta 503 con Retry-After: no se ha podido decidir, y quien llama debe reintentar
// con las mismas credenciales. cause, si la hay, queda para Observe; nunca llega a quien llama.
func unavailable(w http.ResponseWriter, r *http.Request, cause error) {
	RecordError(r, cause)
	w.Header().Set("Retry-After", RetryAfterIndeterminate)
	WriteJSON(w, http.StatusServiceUnavailable, ProblemDetails{Status: http.StatusServiceUnavailable,
		Title: "Service Unavailable", Detail: "authorization could not be determined"})
}

func parseScope(h string) ([]domain.UUID, error) {
	if strings.TrimSpace(h) == "" {
		return nil, nil
	}
	var out []domain.UUID
	for _, s := range strings.Split(h, ",") {
		id, err := domain.ParseUUID(strings.TrimSpace(s))
		if err != nil || id.IsZero() {
			return nil, domain.ErrValidation
		}
		out = append(out, id)
	}
	return out, nil
}
