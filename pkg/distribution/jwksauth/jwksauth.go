// Package jwksauth verifica tokens de acceso JWT RS256 emitidos por un servidor de autorización
// externo, con las claves públicas de su JWKS y sólo con la biblioteca estándar. Verify devuelve nada
// más que (emisor, sujeto): asociar esa identidad a un usuario es cosa de la aplicación.
// ServiceAuthenticator la asocia a un principal de servicio cuando el sujeto es el de su cuenta.
//
// Falla cerrado y dice por qué: un token que no vale envuelve authz.ErrInvalidCredentials (401), y
// unas claves que no se pueden obtener, ErrUnavailable (503 con distribution.Authorize): una caída
// del emisor nunca se disfraza de token erróneo. Ver docs/MCP.md.
package jwksauth

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/jhermoso/karpo-fw-go/pkg/application/authz"
	"github.com/jhermoso/karpo-fw-go/pkg/domain"
)

// Valores por omisión y topes.
const (
	DefaultSkew       = time.Minute
	DefaultMinRefresh = time.Minute
	DefaultTimeout    = 5 * time.Second
	// MaxJWKSBytes es el tamaño máximo de la respuesta del JWKS.
	MaxJWKSBytes = 1 << 20
	// MinKeyBits es el tamaño mínimo del módulo de una clave RSA.
	MinKeyBits = 2048
)

// Config configura el verificador. Issuer, Audience y JWKSURL son obligatorios.
type Config struct {
	// Issuer es el emisor: el claim iss debe ser exactamente éste.
	Issuer string
	// Audience es el recurso: el claim aud (texto o lista) debe contenerlo.
	Audience string
	// JWKSURL es de dónde se leen las claves, explícito y sin descubrimiento: https, o http sólo
	// hacia 127.0.0.1, [::1] o localhost (pruebas y desarrollo).
	JWKSURL string
	// Skew es el desfase de reloj que se tolera en exp y nbf; por omisión, 1 min.
	Skew time.Duration
	// Client hace la petición del JWKS; por omisión, uno con tiempo límite de 5 s que no sigue
	// redirecciones.
	Client *http.Client
	// MinRefresh es el tiempo mínimo entre dos lecturas del JWKS provocadas por un kid desconocido;
	// por omisión, 1 min.
	MinRefresh time.Duration
}

// Identity es lo único que el verificador dice de un token válido.
type Identity struct{ Issuer, Subject string }

// ErrUnavailable: no se pudo comprobar el token porque las claves no están disponibles.
// No envuelve authz.ErrInvalidCredentials ni domain.ErrUnauthorized.
var ErrUnavailable = errors.New("jwksauth: signing keys unavailable")

// Verifier verifica tokens. Es seguro para uso concurrente.
type Verifier struct {
	cfg Config

	mu          sync.Mutex
	keys        map[string]*rsa.PublicKey
	lastAttempt time.Time     // última lectura del JWKS, con o sin éxito
	lastErr     error         // resultado de esa lectura
	inflight    chan struct{} // lectura en curso: se cierra al terminar; nil si no hay ninguna
}

// New valida la configuración y aplica los valores por omisión. No lee el JWKS: se lee con el
// primer token.
func New(c Config) (*Verifier, error) {
	if c.Issuer == "" || c.Audience == "" {
		return nil, errors.New("jwksauth: issuer and audience are required")
	}
	u, err := url.Parse(c.JWKSURL)
	if err != nil || u.Host == "" {
		return nil, errors.New("jwksauth: the JWKS URL must be an absolute URL")
	}
	host := u.Hostname()
	local := host == "127.0.0.1" || host == "::1" || host == "localhost"
	if u.Scheme != "https" && !(u.Scheme == "http" && local) {
		return nil, errors.New("jwksauth: the JWKS URL must be https (http only towards 127.0.0.1, [::1] or localhost)")
	}
	if c.Skew < 0 || c.MinRefresh < 0 {
		return nil, errors.New("jwksauth: skew and minimum refresh cannot be negative")
	}
	if c.Skew == 0 {
		c.Skew = DefaultSkew
	}
	if c.MinRefresh == 0 {
		c.MinRefresh = DefaultMinRefresh
	}
	if c.Client == nil {
		c.Client = &http.Client{Timeout: DefaultTimeout,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	}
	return &Verifier{cfg: c, keys: map[string]*rsa.PublicKey{}}, nil
}

var b64 = base64.RawURLEncoding

func invalid(reason string) error {
	return fmt.Errorf("%w: %s", authz.ErrInvalidCredentials, reason)
}

type header struct {
	Alg  string          `json:"alg"`
	Kid  string          `json:"kid"`
	Typ  *string         `json:"typ"`
	Crit json.RawMessage `json:"crit"`
}

type claims struct {
	Issuer    string   `json:"iss"`
	Subject   string   `json:"sub"`
	Audience  audience `json:"aud"`
	ExpiresAt *float64 `json:"exp"`
	NotBefore *float64 `json:"nbf"`
	Typ       *string  `json:"typ"`
}

// audience acepta el claim aud como texto o como lista.
type audience []string

func (a *audience) UnmarshalJSON(b []byte) error {
	var one string
	if err := json.Unmarshal(b, &one); err == nil {
		*a = audience{one}
		return nil
	}
	var many []string
	if err := json.Unmarshal(b, &many); err != nil {
		return err
	}
	*a = many
	return nil
}

// Verify comprueba el token (en bruto o "Bearer <token>") y devuelve su emisor y su sujeto.
//
// Sin token: authz.ErrNoCredentials. Token que no vale (formato, algoritmo, tipo, kid que el emisor
// no publica, firma, emisor, audiencia, vigencia, sujeto): un error que envuelve
// authz.ErrInvalidCredentials. Claves que no se pueden obtener y que no están en caché: un error
// que cumple errors.Is(err, ErrUnavailable).
func (v *Verifier) Verify(ctx context.Context, token string) (Identity, error) {
	token = strings.TrimSpace(token)
	if len(token) >= 6 && strings.EqualFold(token[:6], "bearer") && (len(token) == 6 || token[6] == ' ') {
		token = strings.TrimSpace(token[6:])
	}
	if token == "" {
		return Identity{}, authz.ErrNoCredentials
	}
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return Identity{}, invalid("malformed token")
	}
	var h header
	if err := decode(parts[0], &h, headerNames...); err != nil {
		return Identity{}, invalid("malformed header")
	}
	// Algoritmo fijo: fuera none, HS* (la confusión de algoritmos con la clave pública) y el resto.
	// jku, jwk y x5u de la cabecera se ignoran: la clave sale sólo del JWKS configurado.
	if h.Alg != "RS256" {
		return Identity{}, invalid("unsupported algorithm")
	}
	if h.Typ != nil && !accessTokenType(*h.Typ) {
		return Identity{}, invalid("not an access token")
	}
	if h.Kid == "" {
		return Identity{}, invalid("missing key id")
	}
	// crit (RFC 7515, sección 4.1.11) nombra extensiones que quien verifica tiene que entender; el
	// verificador no entiende ninguna, así que un crit presente, con cualquier valor (incluido null o
	// una lista vacía, que la norma tampoco admite), rechaza el token.
	if h.Crit != nil {
		return Identity{}, invalid("unsupported critical header")
	}
	sig, err := b64.DecodeString(parts[2])
	if err != nil {
		return Identity{}, invalid("malformed signature")
	}
	key, err := v.key(ctx, h.Kid)
	if err != nil {
		return Identity{}, err
	}
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if rsa.VerifyPKCS1v15(key, crypto.SHA256, digest[:], sig) != nil {
		return Identity{}, invalid("invalid signature")
	}
	var c claims
	if err := decode(parts[1], &c, claimNames...); err != nil {
		return Identity{}, invalid("malformed claims")
	}
	// Se compara en segundos y en coma flotante: un exp o un nbf enormes no desbordan.
	now := float64(domain.Now().UnixNano()) / float64(time.Second)
	skew := v.cfg.Skew.Seconds()
	switch {
	case c.Typ != nil && *c.Typ != "Bearer":
		return Identity{}, invalid("not an access token")
	case c.Issuer != v.cfg.Issuer:
		return Identity{}, invalid("invalid issuer")
	case !contains(c.Audience, v.cfg.Audience):
		return Identity{}, invalid("invalid audience")
	case c.ExpiresAt == nil:
		return Identity{}, invalid("missing expiry")
	case now > *c.ExpiresAt+skew:
		return Identity{}, invalid("token expired")
	case c.NotBefore != nil && now < *c.NotBefore-skew:
		return Identity{}, invalid("token not yet valid")
	case c.Subject == "":
		return Identity{}, invalid("missing subject")
	}
	return Identity{Issuer: c.Issuer, Subject: c.Subject}, nil
}

func accessTokenType(typ string) bool {
	return strings.EqualFold(typ, "JWT") || strings.EqualFold(typ, "at+jwt") || strings.EqualFold(typ, "application/at+jwt")
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// Los nombres que leen header y claims. encoding/json casa los nombres sin distinguir mayúsculas
// (con el plegado de strings.EqualFold, que incluye «ſ» por «s» o «K» por «k») y, si uno se repite,
// se queda con el último; por eso decode los comprueba antes con exactNames.
var (
	headerNames = []string{"alg", "kid", "typ", "crit"}
	claimNames  = []string{"iss", "sub", "aud", "exp", "nbf", "typ"}
)

// decode lee un segmento del token en v. Antes rechaza el objeto si un miembro se repite o si
// encoding/json casaría un miembro con uno de names sin ser exactamente ese nombre: así
// {"sub":"a","Sub":"b"} o {"SUB":"b"} no se leen como sub = "b".
func decode(segment string, v any, names ...string) error {
	raw, err := b64.DecodeString(segment)
	if err != nil {
		return err
	}
	if err := exactNames(raw, names); err != nil {
		return err
	}
	return json.Unmarshal(raw, v)
}

// exactNames recorre los miembros de primer nivel del objeto JSON raw.
func exactNames(raw []byte, names []string) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	if tok, err := dec.Token(); err != nil {
		return err
	} else if tok != json.Delim('{') {
		return errors.New("not a JSON object")
	}
	seen := make(map[string]bool)
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return err
		}
		member, _ := tok.(string)
		if seen[member] {
			return fmt.Errorf("member %q is repeated", member)
		}
		seen[member] = true
		for _, name := range names {
			if member != name && strings.EqualFold(member, name) {
				return fmt.Errorf("member %q is not %q", member, name)
			}
		}
		var value json.RawMessage
		if err := dec.Decode(&value); err != nil {
			return err
		}
	}
	return nil
}

// key devuelve la clave de un kid: de la caché o, si no está, leyendo el JWKS como mucho una vez
// cada MinRefresh. Mientras no toque leer, un kid desconocido se resuelve con lo que dijo la
// última lectura: si falló, las claves siguen sin estar disponibles; si fue bien, el kid no existe.
//
// La lectura no se hace con el cerrojo cogido (un emisor lento no detiene a quien tiene su clave
// en caché) ni con el contexto de quien la provoca (una petición cancelada no deja a los demás sin
// claves): la hace una sola gorrutina con su propio plazo, y quien la necesita la espera.
func (v *Verifier) key(ctx context.Context, kid string) (*rsa.PublicKey, error) {
	v.mu.Lock()
	if key := v.keys[kid]; key != nil {
		v.mu.Unlock()
		return key, nil
	}
	wait := v.inflight
	if now := domain.Now(); wait == nil && (v.lastAttempt.IsZero() || now.Sub(v.lastAttempt) >= v.cfg.MinRefresh) {
		wait = make(chan struct{})
		v.inflight, v.lastAttempt = wait, now
		go v.refresh(wait)
	}
	v.mu.Unlock()

	if wait != nil {
		select {
		case <-wait:
		case <-ctx.Done():
			return nil, fmt.Errorf("%w: %v", ErrUnavailable, ctx.Err())
		}
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if key := v.keys[kid]; key != nil {
		return key, nil
	}
	if v.lastErr != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnavailable, v.lastErr)
	}
	return nil, invalid("unknown key id")
}

// refresh lee el JWKS y anota el resultado. Un fallo no vacía la caché.
func (v *Verifier) refresh(done chan struct{}) {
	ctx := context.Background()
	if v.cfg.Client.Timeout <= 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, DefaultTimeout)
		defer cancel()
	}
	keys, err := v.fetch(ctx)
	v.mu.Lock()
	v.lastErr = err
	if err == nil {
		v.keys = keys // el conjunto entero: una clave retirada por el emisor deja de valer
	}
	v.inflight = nil
	v.mu.Unlock()
	close(done)
}

type jwk struct {
	Kty string `json:"kty"`
	Use string `json:"use"`
	Alg string `json:"alg"`
	Kid string `json:"kid"`
	N   string `json:"n"`
	E   string `json:"e"`
}

// fetch lee el JWKS y se queda con las claves que sirven para verificar RS256: kty RSA, use sig si
// viene, alg RS256 si viene, kid y módulo de 2048 bits o más. Las demás se ignoran.
func (v *Verifier) fetch(ctx context.Context) (map[string]*rsa.PublicKey, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, v.cfg.JWKSURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	res, err := v.cfg.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("JWKS answered status %d", res.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, MaxJWKSBytes+1))
	if err != nil {
		return nil, err
	}
	if len(raw) > MaxJWKSBytes {
		return nil, errors.New("JWKS response too large")
	}
	var set struct {
		Keys *[]jwk `json:"keys"`
	}
	if err := json.Unmarshal(raw, &set); err != nil || set.Keys == nil {
		return nil, errors.New("JWKS response is not a key set")
	}
	keys := map[string]*rsa.PublicKey{}
	for _, k := range *set.Keys {
		if k.Kty != "RSA" || k.Kid == "" || (k.Use != "" && k.Use != "sig") || (k.Alg != "" && k.Alg != "RS256") {
			continue
		}
		n, errN := b64.DecodeString(k.N)
		e, errE := b64.DecodeString(k.E)
		if errN != nil || errE != nil || len(e) == 0 || len(e) > 4 {
			continue
		}
		modulus := new(big.Int).SetBytes(n)
		exponent := int(new(big.Int).SetBytes(e).Int64())
		if modulus.BitLen() < MinKeyBits || exponent < 3 || exponent%2 == 0 {
			continue
		}
		keys[k.Kid] = &rsa.PublicKey{N: modulus, E: exponent}
	}
	return keys, nil
}
