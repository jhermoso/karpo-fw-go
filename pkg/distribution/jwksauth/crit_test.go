package jwksauth_test

import (
	"context"
	"fmt"
	"testing"
	"time"
)

// Una cabecera con crit se rechaza con cualquier valor: el verificador no entiende ninguna extensión
// crítica (RFC 7515, sección 4.1.11). Sin crit, el mismo token entra.
func TestVerify_CriticalHeader(t *testing.T) {
	keys(t)
	setClock(t)
	j := newJWKS(t, jwkOf("a", &keyA.PublicKey, nil))
	v := verifier(t, j)
	claims := fmt.Sprintf(`{"iss":%q,"aud":%q,"exp":%d,"sub":"svc"}`, issuer, audience, t0.Add(5*time.Minute).Unix())

	// Con crit, el token se rechaza antes de leer el JWKS: ni una lectura, aunque el kid sea nuevo.
	for name, header := range map[string]string{
		"unknown kid": `{"alg":"RS256","kid":"z","crit":["exp"]}`,
		"repeated":    `{"alg":"RS256","kid":"z","crit":[],"crit":[]}`,
		"object":      `{"alg":"RS256","kid":"z","crit":{}}`,
		"number":      `{"alg":"RS256","kid":"z","crit":1}`,
	} {
		_, err := v.Verify(context.Background(), signRaw(keyA, header, claims))
		wantInvalid(t, name, err)
	}
	if got := j.hits.Load(); got != 0 {
		t.Fatalf("the JWKS was read %d times before checking crit, want 0", got)
	}

	if _, err := v.Verify(context.Background(), signRaw(keyA, `{"alg":"RS256","kid":"a"}`, claims)); err != nil {
		t.Fatalf("without crit: %v", err)
	}
	for name, header := range map[string]string{
		"extension":  `{"alg":"RS256","kid":"a","crit":["exp"],"exp":1}`,
		"b64":        `{"alg":"RS256","kid":"a","crit":["b64"],"b64":false}`,
		"empty list": `{"alg":"RS256","kid":"a","crit":[]}`,
		"null":       `{"alg":"RS256","kid":"a","crit":null}`,
		"string":     `{"alg":"RS256","kid":"a","crit":"exp"}`,
		"Crit":       `{"alg":"RS256","kid":"a","Crit":["exp"]}`,
		"CRIT":       `{"alg":"RS256","kid":"a","CRIT":[]}`,
	} {
		_, err := v.Verify(context.Background(), signRaw(keyA, header, claims))
		wantInvalid(t, name, err)
	}
}
