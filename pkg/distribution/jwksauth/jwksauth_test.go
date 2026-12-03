package jwksauth_test

import (
	"context"
	"crypto"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jhermoso/karpo-fw-go/pkg/application/authz"
	"github.com/jhermoso/karpo-fw-go/pkg/distribution/jwksauth"
	"github.com/jhermoso/karpo-fw-go/pkg/domain"
)

const (
	issuer   = "https://id.example/realms/demo"
	audience = "https://erp.example/mcp"
)

var b64 = base64.RawURLEncoding

// Las claves se generan una vez: generar RSA es lo lento de estas pruebas.
var (
	keyOnce                  sync.Once
	keyA, keyB, keyC, keyBad *rsa.PrivateKey
)

func keys(t *testing.T) {
	t.Helper()
	keyOnce.Do(func() {
		gen := func(bits int) *rsa.PrivateKey {
			k, err := rsa.GenerateKey(rand.Reader, bits)
			if err != nil {
				panic(err)
			}
			return k
		}
		keyA, keyB, keyC = gen(2048), gen(2048), gen(2048)
		keyBad = gen(2048)
	})
}

type fixedClock struct{ now time.Time }

func (c *fixedClock) Now() time.Time { return c.now }

var t0 = time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)

// setClock fija el reloj del dominio y devuelve con qué moverlo.
func setClock(t *testing.T) *fixedClock {
	t.Helper()
	c := &fixedClock{now: t0}
	t.Cleanup(domain.SetClock(c))
	return c
}

func jwkOf(kid string, pub *rsa.PublicKey, extra map[string]any) map[string]any {
	k := map[string]any{"kty": "RSA", "kid": kid, "n": b64.EncodeToString(pub.N.Bytes()),
		"e": b64.EncodeToString(big.NewInt(int64(pub.E)).Bytes())}
	for name, v := range extra {
		if v == nil {
			delete(k, name)
		} else {
			k[name] = v
		}
	}
	return k
}

// jwks es un emisor de prueba: sirve el conjunto de claves que se le diga y cuenta las lecturas.
type jwks struct {
	srv    *httptest.Server
	hits   atomic.Int32
	mu     sync.Mutex
	body   string
	status int
}

func newJWKS(t *testing.T, keys ...map[string]any) *jwks {
	t.Helper()
	j := &jwks{status: http.StatusOK}
	j.set(keys...)
	j.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		j.hits.Add(1)
		j.mu.Lock()
		body, status := j.body, j.status
		j.mu.Unlock()
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(j.srv.Close)
	return j
}

func (j *jwks) set(keys ...map[string]any) {
	if keys == nil {
		keys = []map[string]any{}
	}
	raw, _ := json.Marshal(map[string]any{"keys": keys})
	j.raw(http.StatusOK, string(raw))
}

func (j *jwks) raw(status int, body string) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.status, j.body = status, body
}

func verifier(t *testing.T, j *jwks) *jwksauth.Verifier {
	t.Helper()
	v, err := jwksauth.New(jwksauth.Config{Issuer: issuer, Audience: audience, JWKSURL: j.srv.URL})
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func goodClaims() map[string]any {
	return map[string]any{"iss": issuer, "aud": audience, "sub": "user-1", "exp": t0.Add(5 * time.Minute).Unix()}
}

func with(base map[string]any, changes map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range base {
		out[k] = v
	}
	for k, v := range changes {
		if v == nil {
			delete(out, k)
		} else {
			out[k] = v
		}
	}
	return out
}

func segment(v any) string {
	raw, _ := json.Marshal(v)
	return b64.EncodeToString(raw)
}

// sign firma un token RS256 con la cabecera y los claims dados.
func sign(key *rsa.PrivateKey, header, claims map[string]any) string {
	unsigned := segment(header) + "." + segment(claims)
	digest := sha256.Sum256([]byte(unsigned))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
	if err != nil {
		panic(err)
	}
	return unsigned + "." + b64.EncodeToString(sig)
}

func rs256(kid string) map[string]any {
	return map[string]any{"alg": "RS256", "kid": kid, "typ": "JWT"}
}

func wantInvalid(t *testing.T, name string, err error) {
	t.Helper()
	if !errors.Is(err, authz.ErrInvalidCredentials) || errors.Is(err, jwksauth.ErrUnavailable) {
		t.Errorf("%s: error %v, want one wrapping authz.ErrInvalidCredentials", name, err)
	}
}

func wantUnavailable(t *testing.T, name string, err error) {
	t.Helper()
	if !errors.Is(err, jwksauth.ErrUnavailable) || errors.Is(err, authz.ErrInvalidCredentials) || errors.Is(err, domain.ErrUnauthorized) {
		t.Errorf("%s: error %v, want ErrUnavailable and nothing about credentials", name, err)
	}
}

func TestVerify_GoodToken(t *testing.T) {
	keys(t)
	setClock(t)
	j := newJWKS(t, jwkOf("a", &keyA.PublicKey, map[string]any{"use": "sig", "alg": "RS256"}))
	v := verifier(t, j)
	token := sign(keyA, rs256("a"), goodClaims())
	for _, credentials := range []string{token, "Bearer " + token, "bearer  " + token + " "} {
		id, err := v.Verify(context.Background(), credentials)
		if err != nil || id != (jwksauth.Identity{Issuer: issuer, Subject: "user-1"}) {
			t.Fatalf("got %+v, %v", id, err)
		}
	}
	// La audiencia como lista, y un token sin typ en la cabecera, también valen.
	token = sign(keyA, map[string]any{"alg": "RS256", "kid": "a"}, with(goodClaims(), map[string]any{"aud": []string{"other", audience}}))
	if _, err := v.Verify(context.Background(), token); err != nil {
		t.Errorf("audience list: %v", err)
	}
	// Las claves se guardan: tres tokens, una sola lectura del JWKS.
	if got := j.hits.Load(); got != 1 {
		t.Errorf("the JWKS was read %d times, want 1", got)
	}
}

func TestVerify_NoToken(t *testing.T) {
	keys(t)
	j := newJWKS(t)
	v := verifier(t, j)
	for _, credentials := range []string{"", "   ", "Bearer ", "Bearer    "} {
		if _, err := v.Verify(context.Background(), credentials); !errors.Is(err, authz.ErrNoCredentials) {
			t.Errorf("%q: error %v, want ErrNoCredentials", credentials, err)
		}
	}
	if j.hits.Load() != 0 {
		t.Error("no token, no JWKS read")
	}
}

// Punto 1: algoritmo fijo RS256.
func TestVerify_Algorithm(t *testing.T) {
	keys(t)
	setClock(t)
	j := newJWKS(t, jwkOf("a", &keyA.PublicKey, nil))
	v := verifier(t, j)
	claims := goodClaims()

	// none: sin firma.
	none := segment(map[string]any{"alg": "none", "kid": "a"}) + "." + segment(claims) + "."
	// HS256 firmado con la clave pública como secreto (confusión de algoritmos).
	hsUnsigned := segment(map[string]any{"alg": "HS256", "kid": "a"}) + "." + segment(claims)
	mac := hmac.New(sha256.New, x509.MarshalPKCS1PublicKey(&keyA.PublicKey))
	mac.Write([]byte(hsUnsigned))
	hs := hsUnsigned + "." + b64.EncodeToString(mac.Sum(nil))

	tokens := map[string]string{"none": none, "HS256 with the public key": hs}
	// Una firma RS256 correcta bajo otro nombre de algoritmo tampoco vale.
	for _, alg := range []string{"RS384", "RS512", "PS256", "ES256", "HS384", "rs256", ""} {
		tokens["alg "+alg] = sign(keyA, map[string]any{"alg": alg, "kid": "a"}, claims)
	}
	tokens["no alg"] = sign(keyA, map[string]any{"kid": "a"}, claims)
	for name, token := range tokens {
		_, err := v.Verify(context.Background(), token)
		wantInvalid(t, name, err)
	}
	// El algoritmo se rechaza antes de leer el JWKS.
	if j.hits.Load() != 0 {
		t.Errorf("the JWKS was read %d times for tokens with a bad algorithm", j.hits.Load())
	}
}

// Punto 2: la clave sale del kid y sólo del JWKS configurado.
func TestVerify_KeySelection(t *testing.T) {
	keys(t)
	setClock(t)
	small, err := rsa.GenerateKey(rand.Reader, 1024) //nolint:gosec // la prueba necesita una clave demasiado corta
	if err != nil {
		t.Fatal(err)
	}
	var rogueHits atomic.Int32
	rogue := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		rogueHits.Add(1)
		raw, _ := json.Marshal(map[string]any{"keys": []any{jwkOf("evil", &keyBad.PublicKey, nil)}})
		_, _ = w.Write(raw)
	}))
	defer rogue.Close()

	even := jwkOf("even", &keyC.PublicKey, map[string]any{"e": b64.EncodeToString([]byte{4})})
	j := newJWKS(t,
		jwkOf("a", &keyA.PublicKey, map[string]any{"use": "sig"}),
		jwkOf("enc", &keyB.PublicKey, map[string]any{"use": "enc"}),
		jwkOf("ec", &keyB.PublicKey, map[string]any{"kty": "EC"}),
		jwkOf("rs512", &keyB.PublicKey, map[string]any{"alg": "RS512"}),
		jwkOf("small", &small.PublicKey, nil),
		jwkOf("", &keyB.PublicKey, nil),
		jwkOf("bad-n", &keyB.PublicKey, map[string]any{"n": "***"}),
		jwkOf("bad-e", &keyB.PublicKey, map[string]any{"e": "***"}),
		jwkOf("no-e", &keyB.PublicKey, map[string]any{"e": ""}),
		jwkOf("long-e", &keyB.PublicKey, map[string]any{"e": b64.EncodeToString([]byte{1, 0, 0, 0, 1})}),
		jwkOf("one-e", &keyB.PublicKey, map[string]any{"e": b64.EncodeToString([]byte{1})}),
		even,
		jwkOf("padded-e", &keyC.PublicKey, map[string]any{"e": b64.EncodeToString([]byte{0, 1, 0, 1})}),
	)
	v := verifier(t, j)
	ctx := context.Background()

	if _, err := v.Verify(ctx, sign(keyA, rs256("a"), goodClaims())); err != nil {
		t.Fatalf("the good key must work: %v", err)
	}
	// Un exponente de cuatro bytes (65537 con un cero delante) es el más largo que se admite.
	if _, err := v.Verify(ctx, sign(keyC, rs256("padded-e"), goodClaims())); err != nil {
		t.Errorf("a four-byte exponent must work: %v", err)
	}
	cases := map[string]string{
		// Firmado con otra clave, que el atacante ofrece en la cabecera por jwk, jku y x5u: se ignoran.
		"embedded jwk, jku and x5u": sign(keyBad, map[string]any{"alg": "RS256", "kid": "a",
			"jwk": jwkOf("a", &keyBad.PublicKey, nil), "jku": rogue.URL, "x5u": rogue.URL}, goodClaims()),
		"kid only in the jku":     sign(keyBad, map[string]any{"alg": "RS256", "kid": "evil", "jku": rogue.URL}, goodClaims()),
		"signed with another key": sign(keyB, rs256("a"), goodClaims()),
		"no kid":                  sign(keyA, map[string]any{"alg": "RS256"}, goodClaims()),
		"unknown kid":             sign(keyA, rs256("zzz"), goodClaims()),
		"key with use enc":        sign(keyB, rs256("enc"), goodClaims()),
		"key that is not RSA":     sign(keyB, rs256("ec"), goodClaims()),
		"key for another alg":     sign(keyB, rs256("rs512"), goodClaims()),
		"key of 1024 bits":        sign(small, rs256("small"), goodClaims()),
		"key with a bad modulus":  sign(keyB, rs256("bad-n"), goodClaims()),
		"key with a bad exponent": sign(keyB, rs256("bad-e"), goodClaims()),
		"key without exponent":    sign(keyB, rs256("no-e"), goodClaims()),
		"key with a long e":       sign(keyB, rs256("long-e"), goodClaims()),
		"key with e = 1":          sign(keyB, rs256("one-e"), goodClaims()),
		"key with an even e":      sign(keyC, rs256("even"), goodClaims()),
	}
	for name, token := range cases {
		_, err := v.Verify(ctx, token)
		wantInvalid(t, name, err)
	}
	if rogueHits.Load() != 0 {
		t.Errorf("the verifier followed a URL from the token header %d times", rogueHits.Load())
	}
}

func TestVerify_MalformedTokens(t *testing.T) {
	keys(t)
	setClock(t)
	j := newJWKS(t, jwkOf("a", &keyA.PublicKey, nil))
	v := verifier(t, j)
	good := sign(keyA, rs256("a"), goodClaims())
	parts := strings.Split(good, ".")
	unsignedBadClaims := segment(rs256("a")) + "." + b64.EncodeToString([]byte("not json"))
	digest := sha256.Sum256([]byte(unsignedBadClaims))
	sig, _ := rsa.SignPKCS1v15(rand.Reader, keyA, crypto.SHA256, digest[:])
	cases := map[string]string{
		"one segment":            "abc",
		"two segments":           parts[0] + "." + parts[1],
		"four segments":          good + ".x",
		"header not base64":      "***." + parts[1] + "." + parts[2],
		"header not JSON":        b64.EncodeToString([]byte("not json")) + "." + parts[1] + "." + parts[2],
		"signature not base64":   parts[0] + "." + parts[1] + ".***",
		"empty signature":        parts[0] + "." + parts[1] + ".",
		"truncated signature":    parts[0] + "." + parts[1] + "." + parts[2][:20],
		"tampered claims":        parts[0] + "." + segment(with(goodClaims(), map[string]any{"sub": "admin"})) + "." + parts[2],
		"signed claims not JSON": unsignedBadClaims + "." + b64.EncodeToString(sig),
	}
	for name, token := range cases {
		_, err := v.Verify(context.Background(), token)
		wantInvalid(t, name, err)
	}
}

// Punto 3: iss exacto, aud contiene el recurso, exp obligatorio, nbf si viene, desfase acotado, sub no vacío.
func TestVerify_Claims(t *testing.T) {
	keys(t)
	clock := setClock(t)
	j := newJWKS(t, jwkOf("a", &keyA.PublicKey, nil))
	v := verifier(t, j)
	exp := func(d time.Duration) int64 { return t0.Add(d).Unix() }
	cases := []struct {
		name    string
		changes map[string]any
		valid   bool
	}{
		{"as issued", nil, true},
		{"another issuer", map[string]any{"iss": "https://evil.example"}, false},
		{"issuer with a trailing slash", map[string]any{"iss": issuer + "/"}, false},
		{"no issuer", map[string]any{"iss": nil}, false},
		{"another audience", map[string]any{"aud": "https://other.example"}, false},
		{"audience list without the resource", map[string]any{"aud": []string{"a", "b"}}, false},
		{"audience that only starts the same", map[string]any{"aud": audience + "/x"}, false},
		{"no audience", map[string]any{"aud": nil}, false},
		{"empty audience list", map[string]any{"aud": []string{}}, false},
		{"audience is a number", map[string]any{"aud": 7}, false},
		{"no expiry", map[string]any{"exp": nil}, false},
		{"expiry is a string", map[string]any{"exp": "tomorrow"}, false},
		{"expired beyond the skew", map[string]any{"exp": exp(-time.Minute - time.Second)}, false},
		{"expired exactly at the skew", map[string]any{"exp": exp(-time.Minute)}, true},
		{"expired within the skew", map[string]any{"exp": exp(-30 * time.Second)}, true},
		{"fractional expiry", map[string]any{"exp": float64(exp(-time.Minute)) - 0.5}, false},
		{"not yet valid beyond the skew", map[string]any{"nbf": exp(time.Minute + time.Second)}, false},
		{"not yet valid exactly at the skew", map[string]any{"nbf": exp(time.Minute)}, true},
		{"not yet valid within the skew", map[string]any{"nbf": exp(30 * time.Second)}, true},
		{"already valid", map[string]any{"nbf": exp(-time.Hour)}, true},
		{"nbf of zero", map[string]any{"nbf": 0}, true},
		{"expiry far beyond what nanoseconds can hold", map[string]any{"exp": 9999999999}, true},
		{"astronomical expiry", map[string]any{"exp": 1e30}, true},
		{"negative expiry", map[string]any{"exp": -1e30}, false},
		{"nbf far beyond what nanoseconds can hold", map[string]any{"nbf": 9999999999}, false},
		{"astronomical nbf", map[string]any{"nbf": 1e30}, false},
		{"negative nbf", map[string]any{"nbf": -1e30}, true},
		{"no subject", map[string]any{"sub": nil}, false},
		{"empty subject", map[string]any{"sub": ""}, false},
		{"subject is a number", map[string]any{"sub": 7}, false},
	}
	for _, tc := range cases {
		_, err := v.Verify(context.Background(), sign(keyA, rs256("a"), with(goodClaims(), tc.changes)))
		if tc.valid && err != nil {
			t.Errorf("%s: %v", tc.name, err)
		}
		if !tc.valid {
			wantInvalid(t, tc.name, err)
		}
	}
	// El mismo token deja de valer cuando pasa su caducidad más el desfase.
	token := sign(keyA, rs256("a"), goodClaims())
	clock.now = t0.Add(6 * time.Minute)
	if _, err := v.Verify(context.Background(), token); err != nil {
		t.Errorf("within the skew: %v", err)
	}
	clock.now = t0.Add(6*time.Minute + time.Second)
	_, err := v.Verify(context.Background(), token)
	wantInvalid(t, "after expiry plus skew", err)
}

func TestVerify_ConfiguredSkew(t *testing.T) {
	keys(t)
	setClock(t)
	j := newJWKS(t, jwkOf("a", &keyA.PublicKey, nil))
	v, err := jwksauth.New(jwksauth.Config{Issuer: issuer, Audience: audience, JWKSURL: j.srv.URL, Skew: 10 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := v.Verify(context.Background(), sign(keyA, rs256("a"), with(goodClaims(), map[string]any{"exp": t0.Add(-10 * time.Second).Unix()}))); err != nil {
		t.Errorf("at the skew: %v", err)
	}
	_, err = v.Verify(context.Background(), sign(keyA, rs256("a"), with(goodClaims(), map[string]any{"exp": t0.Add(-11 * time.Second).Unix()})))
	wantInvalid(t, "beyond a skew of 10 s", err)
	_, err = v.Verify(context.Background(), sign(keyA, rs256("a"), with(goodClaims(), map[string]any{"nbf": t0.Add(11 * time.Second).Unix()})))
	wantInvalid(t, "nbf beyond a skew of 10 s", err)
}

// Punto 5: sólo tokens de acceso.
func TestVerify_TokenType(t *testing.T) {
	keys(t)
	setClock(t)
	j := newJWKS(t, jwkOf("a", &keyA.PublicKey, nil))
	v := verifier(t, j)
	for typ, valid := range map[string]bool{"JWT": true, "jwt": true, "at+jwt": true, "AT+JWT": true, "application/at+jwt": true,
		"ID": false, "id+jwt": false, "Refresh": false, "dpop+jwt": false, "": false} {
		_, err := v.Verify(context.Background(), sign(keyA, map[string]any{"alg": "RS256", "kid": "a", "typ": typ}, goodClaims()))
		if valid && err != nil {
			t.Errorf("header typ %q: %v", typ, err)
		}
		if !valid {
			wantInvalid(t, "header typ "+typ, err)
		}
	}
	for _, typ := range []any{"ID", "Refresh", "Offline", "bearer", "", 7} {
		_, err := v.Verify(context.Background(), sign(keyA, rs256("a"), with(goodClaims(), map[string]any{"typ": typ})))
		wantInvalid(t, "claim typ", err)
	}
	if _, err := v.Verify(context.Background(), sign(keyA, rs256("a"), with(goodClaims(), map[string]any{"typ": "Bearer"}))); err != nil {
		t.Errorf("claim typ Bearer: %v", err)
	}
	// Un typ de cabecera que no es texto es un token mal formado.
	_, err := v.Verify(context.Background(), sign(keyA, map[string]any{"alg": "RS256", "kid": "a", "typ": 7}, goodClaims()))
	wantInvalid(t, "header typ number", err)
}

// Punto 4: caché de claves y refresco acotado ante un kid desconocido.
func TestVerify_CacheAndRefresh(t *testing.T) {
	keys(t)
	clock := setClock(t)
	j := newJWKS(t, jwkOf("a", &keyA.PublicKey, nil))
	v := verifier(t, j)
	ctx := context.Background()
	tokenA := sign(keyA, rs256("a"), with(goodClaims(), map[string]any{"exp": t0.Add(time.Hour).Unix()}))
	tokenB := sign(keyB, rs256("b"), with(goodClaims(), map[string]any{"exp": t0.Add(time.Hour).Unix()}))

	if _, err := v.Verify(ctx, tokenA); err != nil {
		t.Fatal(err)
	}
	// Un kid desconocido justo después de leer: no se vuelve a leer, y es un token no válido.
	for i := 0; i < 5; i++ {
		_, err := v.Verify(ctx, tokenB)
		wantInvalid(t, "unknown kid before MinRefresh", err)
	}
	if got := j.hits.Load(); got != 1 {
		t.Fatalf("the JWKS was read %d times, want 1 (one refresh per MinRefresh)", got)
	}
	// El emisor rota: publica b y retira a. Antes de MinRefresh no se ve; al cumplirse, sí.
	j.set(jwkOf("b", &keyB.PublicKey, nil))
	clock.now = t0.Add(time.Minute - time.Second)
	_, err := v.Verify(ctx, tokenB)
	wantInvalid(t, "one second before MinRefresh", err)
	if got := j.hits.Load(); got != 1 {
		t.Fatalf("read %d times before MinRefresh", got)
	}
	clock.now = t0.Add(time.Minute)
	if _, err := v.Verify(ctx, tokenB); err != nil {
		t.Fatalf("after MinRefresh the new key must be found: %v", err)
	}
	if got := j.hits.Load(); got != 2 {
		t.Fatalf("read %d times, want 2", got)
	}
	// La clave retirada deja de valer: el conjunto se sustituye entero (y no provoca otra lectura todavía).
	_, err = v.Verify(ctx, tokenA)
	wantInvalid(t, "retired key", err)
	if got := j.hits.Load(); got != 2 {
		t.Fatalf("read %d times, want 2", got)
	}
}

func TestVerify_ConfiguredMinRefresh(t *testing.T) {
	keys(t)
	clock := setClock(t)
	j := newJWKS(t, jwkOf("a", &keyA.PublicKey, nil))
	v, err := jwksauth.New(jwksauth.Config{Issuer: issuer, Audience: audience, JWKSURL: j.srv.URL, MinRefresh: 10 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	unknown := sign(keyB, rs256("b"), goodClaims())
	_, _ = v.Verify(context.Background(), unknown)
	clock.now = t0.Add(9 * time.Second)
	_, _ = v.Verify(context.Background(), unknown)
	if got := j.hits.Load(); got != 1 {
		t.Fatalf("read %d times before 10 s, want 1", got)
	}
	clock.now = t0.Add(10 * time.Second)
	_, _ = v.Verify(context.Background(), unknown)
	if got := j.hits.Load(); got != 2 {
		t.Fatalf("read %d times at 10 s, want 2", got)
	}
}

// Punto 6: falla cerrado y lo dice.
func TestVerify_JWKSDown(t *testing.T) {
	keys(t)
	clock := setClock(t)
	j := newJWKS(t, jwkOf("a", &keyA.PublicKey, nil))
	ctx := context.Background()
	tokenA := sign(keyA, rs256("a"), with(goodClaims(), map[string]any{"exp": t0.Add(time.Hour).Unix()}))
	tokenB := sign(keyB, rs256("b"), with(goodClaims(), map[string]any{"exp": t0.Add(time.Hour).Unix()}))

	// Con la clave en caché, una caída no se nota.
	warm := verifier(t, j)
	if _, err := warm.Verify(ctx, tokenA); err != nil {
		t.Fatal(err)
	}
	// Sin clave en caché, una caída es ErrUnavailable: nunca un token erróneo.
	cold := verifier(t, j)
	j.srv.Close()
	if _, err := warm.Verify(ctx, tokenA); err != nil {
		t.Errorf("JWKS down with the key cached: %v", err)
	}
	_, err := cold.Verify(ctx, tokenA)
	wantUnavailable(t, "JWKS down without cache", err)
	// Y lo sigue siendo mientras no toque reintentar (no pasa a «kid desconocido»).
	_, err = cold.Verify(ctx, tokenA)
	wantUnavailable(t, "JWKS down, second token before MinRefresh", err)
	// Un kid que no está en caché, con el JWKS caído tras una lectura buena: no se puede saber.
	clock.now = t0.Add(time.Minute)
	_, err = warm.Verify(ctx, tokenB)
	wantUnavailable(t, "unknown kid while the JWKS is down", err)
	// La caché buena sobrevive a un refresco fallido.
	if _, err := warm.Verify(ctx, tokenA); err != nil {
		t.Errorf("a failed refresh must not empty the cache: %v", err)
	}
}

func TestVerify_JWKSRecovers(t *testing.T) {
	keys(t)
	clock := setClock(t)
	j := newJWKS(t, jwkOf("a", &keyA.PublicKey, nil))
	v := verifier(t, j)
	token := sign(keyA, rs256("a"), with(goodClaims(), map[string]any{"exp": t0.Add(time.Hour).Unix()}))
	j.raw(http.StatusServiceUnavailable, "down")
	_, err := v.Verify(context.Background(), token)
	wantUnavailable(t, "JWKS answering 503", err)
	j.set(jwkOf("a", &keyA.PublicKey, nil))
	_, err = v.Verify(context.Background(), token)
	wantUnavailable(t, "before MinRefresh the failure stands", err)
	clock.now = t0.Add(time.Minute)
	if _, err := v.Verify(context.Background(), token); err != nil {
		t.Fatalf("after MinRefresh the JWKS is read again: %v", err)
	}
}

func TestVerify_InvalidJWKSResponses(t *testing.T) {
	keys(t)
	setClock(t)
	token := sign(keyA, rs256("a"), goodClaims())
	good, _ := json.Marshal(map[string]any{"keys": []any{jwkOf("a", &keyA.PublicKey, nil)}})
	pad := func(n int) string { // un JWKS válido de exactamente n bytes
		head := `{"pad":"`
		tail := `","keys":` + string(good[len(`{"keys":`):])
		return head + strings.Repeat("x", n-len(head)-len(tail)) + tail
	}
	unavailable := map[string]struct {
		status int
		body   string
	}{
		"status 500":             {500, string(good)},
		"status 404":             {404, string(good)},
		"status 201":             {201, string(good)},
		"redirect":               {302, string(good)},
		"not JSON":               {200, "<html>"},
		"no keys member":         {200, `{}`},
		"keys is null":           {200, `{"keys":null}`},
		"keys is not a list":     {200, `{"keys":"x"}`},
		"empty body":             {200, ``},
		"larger than 1 MiB":      {200, pad(jwksauth.MaxJWKSBytes + 1)},
		"much larger than 1 MiB": {200, pad(3 * jwksauth.MaxJWKSBytes)},
	}
	for name, tc := range unavailable {
		j := newJWKS(t)
		j.raw(tc.status, tc.body)
		_, err := verifier(t, j).Verify(context.Background(), token)
		wantUnavailable(t, name, err)
	}
	// Un JWKS de exactamente 1 MiB es válido.
	j := newJWKS(t)
	j.raw(200, pad(jwksauth.MaxJWKSBytes))
	if _, err := verifier(t, j).Verify(context.Background(), token); err != nil {
		t.Errorf("a JWKS of exactly 1 MiB: %v", err)
	}
	// Un JWKS bien formado y vacío es una lectura correcta: el kid no existe.
	j = newJWKS(t)
	_, err := verifier(t, j).Verify(context.Background(), token)
	wantInvalid(t, "empty key set", err)
}

func TestVerify_TimeoutAndCancellation(t *testing.T) {
	keys(t)
	setClock(t)
	release := make(chan struct{})
	slow := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-release }))
	defer slow.Close()
	defer close(release)
	token := sign(keyA, rs256("a"), goodClaims())

	v, err := jwksauth.New(jwksauth.Config{Issuer: issuer, Audience: audience, JWKSURL: slow.URL,
		Client: &http.Client{Timeout: 50 * time.Millisecond}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = v.Verify(context.Background(), token)
	wantUnavailable(t, "client timeout", err)

	v, _ = jwksauth.New(jwksauth.Config{Issuer: issuer, Audience: audience, JWKSURL: slow.URL})
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err = v.Verify(ctx, token)
	wantUnavailable(t, "context deadline", err)
	if time.Since(start) > 3*time.Second {
		t.Errorf("the request did not honor the context: %v", time.Since(start))
	}
}

// Una petición cancelada mientras se lee el JWKS no deja a las demás sin claves, y un emisor lento
// no detiene a quien ya tiene su clave en caché.
func TestVerify_CancelledOrSlowReadDoesNotAffectOthers(t *testing.T) {
	keys(t)
	clock := setClock(t)
	var slow atomic.Bool
	release := make(chan struct{})
	body, _ := json.Marshal(map[string]any{"keys": []any{jwkOf("a", &keyA.PublicKey, nil), jwkOf("b", &keyB.PublicKey, nil)}})
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		if slow.Load() {
			<-release
		}
		_, _ = w.Write(body)
	}))
	defer srv.Close()
	v, err := jwksauth.New(jwksauth.Config{Issuer: issuer, Audience: audience, JWKSURL: srv.URL})
	if err != nil {
		t.Fatal(err)
	}
	long := map[string]any{"exp": t0.Add(time.Hour).Unix()}
	tokenA := sign(keyA, rs256("a"), with(goodClaims(), long))
	tokenB := sign(keyB, rs256("b"), with(goodClaims(), long))

	// Arranque en frío con el emisor lento: quien provoca la lectura se cansa y se va.
	slow.Store(true)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	_, err = v.Verify(ctx, tokenA)
	cancel()
	wantUnavailable(t, "the caller that gave up", err)
	// Otro llega mientras tanto, espera a la misma lectura y, cuando el emisor contesta, entra.
	got := make(chan error, 1)
	go func() { _, err := v.Verify(context.Background(), tokenA); got <- err }()
	select {
	case err := <-got:
		t.Fatalf("the second caller must wait for the read in flight, got %v", err)
	case <-time.After(100 * time.Millisecond):
	}
	close(release)
	if err := <-got; err != nil {
		t.Fatalf("a cancelled request left the others without keys: %v", err)
	}
	if hits.Load() != 1 {
		t.Errorf("the JWKS was read %d times, want 1 (single flight)", hits.Load())
	}

	// Con la clave en caché, una lectura lenta provocada por un kid desconocido no hace esperar.
	release = make(chan struct{})
	defer close(release)
	clock.now = t0.Add(time.Minute)
	go func() { _, _ = v.Verify(context.Background(), sign(keyC, rs256("zzz"), goodClaims())) }()
	for i := 0; hits.Load() < 2 && i < 200; i++ {
		time.Sleep(5 * time.Millisecond)
	}
	start := time.Now()
	if _, err := v.Verify(context.Background(), tokenB); err != nil || time.Since(start) > time.Second {
		t.Fatalf("a cached key waited for the read: %v after %v", err, time.Since(start))
	}
}

// Dos claves con el mismo kid en el JWKS: vale la última, y sólo ésa.
func TestVerify_DuplicateKid(t *testing.T) {
	keys(t)
	setClock(t)
	j := newJWKS(t, jwkOf("a", &keyA.PublicKey, nil), jwkOf("a", &keyB.PublicKey, nil))
	v := verifier(t, j)
	if _, err := v.Verify(context.Background(), sign(keyB, rs256("a"), goodClaims())); err != nil {
		t.Errorf("the last key with a kid wins: %v", err)
	}
	_, err := v.Verify(context.Background(), sign(keyA, rs256("a"), goodClaims()))
	wantInvalid(t, "the first key with a repeated kid", err)
}

func TestNew_DefaultClientDoesNotFollowRedirects(t *testing.T) {
	keys(t)
	setClock(t)
	target := newJWKS(t, jwkOf("a", &keyA.PublicKey, nil))
	redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.srv.URL, http.StatusFound)
	}))
	defer redirect.Close()
	v, err := jwksauth.New(jwksauth.Config{Issuer: issuer, Audience: audience, JWKSURL: redirect.URL})
	if err != nil {
		t.Fatal(err)
	}
	_, err = v.Verify(context.Background(), sign(keyA, rs256("a"), goodClaims()))
	wantUnavailable(t, "redirecting JWKS", err)
	if target.hits.Load() != 0 {
		t.Error("the keys must come only from the configured URL")
	}
}

func TestNew_Config(t *testing.T) {
	base := jwksauth.Config{Issuer: issuer, Audience: audience, JWKSURL: "https://id.example/jwks"}
	change := func(f func(*jwksauth.Config)) jwksauth.Config { c := base; f(&c); return c }
	valid := map[string]jwksauth.Config{
		"https":                 base,
		"http to 127.0.0.1":     change(func(c *jwksauth.Config) { c.JWKSURL = "http://127.0.0.1:8080/jwks" }),
		"http to localhost":     change(func(c *jwksauth.Config) { c.JWKSURL = "http://localhost/jwks" }),
		"http to [::1]":         change(func(c *jwksauth.Config) { c.JWKSURL = "http://[::1]:9000/jwks" }),
		"explicit skew/refresh": change(func(c *jwksauth.Config) { c.Skew, c.MinRefresh = time.Second, time.Hour }),
	}
	for name, c := range valid {
		if _, err := jwksauth.New(c); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	invalid := map[string]jwksauth.Config{
		"no issuer":                change(func(c *jwksauth.Config) { c.Issuer = "" }),
		"no audience":              change(func(c *jwksauth.Config) { c.Audience = "" }),
		"no URL":                   change(func(c *jwksauth.Config) { c.JWKSURL = "" }),
		"relative URL":             change(func(c *jwksauth.Config) { c.JWKSURL = "/jwks" }),
		"unparseable URL":          change(func(c *jwksauth.Config) { c.JWKSURL = "https://id.example/%zz" }),
		"http to another host":     change(func(c *jwksauth.Config) { c.JWKSURL = "http://id.example/jwks" }),
		"http to a lookalike":      change(func(c *jwksauth.Config) { c.JWKSURL = "http://localhost.evil.example/jwks" }),
		"http to another loopback": change(func(c *jwksauth.Config) { c.JWKSURL = "http://127.0.0.2/jwks" }),
		"http with userinfo trick": change(func(c *jwksauth.Config) { c.JWKSURL = "http://localhost@evil.example/jwks" }),
		"ftp":                      change(func(c *jwksauth.Config) { c.JWKSURL = "ftp://localhost/jwks" }),
		"file":                     change(func(c *jwksauth.Config) { c.JWKSURL = "file:///etc/jwks" }),
		"scheme-less to localhost": change(func(c *jwksauth.Config) { c.JWKSURL = "//localhost/jwks" }),
		"negative skew":            change(func(c *jwksauth.Config) { c.Skew = -time.Second }),
		"negative minimum refresh": change(func(c *jwksauth.Config) { c.MinRefresh = -time.Second }),
	}
	for name, c := range invalid {
		if _, err := jwksauth.New(c); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}

func TestVerify_ConcurrentUse(t *testing.T) {
	keys(t)
	setClock(t)
	j := newJWKS(t, jwkOf("a", &keyA.PublicKey, nil))
	v := verifier(t, j)
	token := sign(keyA, rs256("a"), goodClaims())
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := v.Verify(context.Background(), token); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if got := j.hits.Load(); got != 1 {
		t.Errorf("the JWKS was read %d times, want 1", got)
	}
}

// Un cliente propio sin tiempo límite no deja la lectura del JWKS colgada: se le pone el plazo por omisión.
func TestVerify_ClientWithoutTimeoutGetsTheDefaultDeadline(t *testing.T) {
	keys(t)
	token := sign(keyA, rs256("a"), goodClaims())
	t.Parallel()
	release := make(chan struct{})
	hung := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-release }))
	defer hung.Close()
	defer close(release)
	v, err := jwksauth.New(jwksauth.Config{Issuer: issuer, Audience: audience, JWKSURL: hung.URL, Client: &http.Client{}})
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { _, err := v.Verify(context.Background(), token); done <- err }()
	select {
	case err := <-done:
		wantUnavailable(t, "hung JWKS", err)
	case <-time.After(jwksauth.DefaultTimeout + 5*time.Second):
		t.Fatal("the JWKS read has no deadline")
	}
}
