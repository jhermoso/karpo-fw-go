package jwksauth_test

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"fmt"
	"testing"
	"time"
)

// signRaw firma un token RS256 con la cabecera y los claims tal cual, en JSON: así caben miembros
// repetidos o con otra caja, que un map no puede expresar.
func signRaw(key *rsa.PrivateKey, header, claims string) string {
	unsigned := b64.EncodeToString([]byte(header)) + "." + b64.EncodeToString([]byte(claims))
	digest := sha256.Sum256([]byte(unsigned))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
	if err != nil {
		panic(err)
	}
	return unsigned + "." + b64.EncodeToString(sig)
}

// Un claim registrado sólo vale con su nombre exacto: ni con otra caja ni repetido, aunque el emisor
// lo firme. Sin esto, encoding/json leería {"sub":"otro","Sub":"svc"} o {"SUB":"svc"} como sub = svc.
func TestVerify_ClaimNamesAreExact(t *testing.T) {
	keys(t)
	setClock(t)
	v := verifier(t, newJWKS(t, jwkOf("a", &keyA.PublicKey, nil)))
	const header = `{"alg":"RS256","kid":"a","typ":"JWT"}`
	exp := t0.Add(5 * time.Minute).Unix()
	base := fmt.Sprintf(`"iss":%q,"aud":%q,"exp":%d`, issuer, audience, exp)

	// El token exacto entra; un claim desconocido con cualquier caja, también.
	good := `{` + base + `,"sub":"svc","Name":"x","SUBJECT":"y"}`
	if id, err := v.Verify(context.Background(), signRaw(keyA, header, good)); err != nil || id.Subject != "svc" {
		t.Fatalf("exact claims: %+v, %v", id, err)
	}

	bad := map[string]string{
		"Sub":                    `{` + base + `,"sub":"otro","Sub":"svc"}`,
		"SUB alone":              `{` + base + `,"SUB":"svc"}`,
		"sub with long s":        `{` + base + `,"ſub":"svc"}`,
		"sub repeated":           `{` + base + `,"sub":"otro","sub":"svc"}`,
		"Iss":                    fmt.Sprintf(`{"iss":"https://evil.example","Iss":%q,"aud":%q,"exp":%d,"sub":"svc"}`, issuer, audience, exp),
		"ISS alone":              fmt.Sprintf(`{"ISS":%q,"aud":%q,"exp":%d,"sub":"svc"}`, issuer, audience, exp),
		"iss repeated":           fmt.Sprintf(`{"iss":"https://evil.example","iss":%q,"aud":%q,"exp":%d,"sub":"svc"}`, issuer, audience, exp),
		"Aud":                    fmt.Sprintf(`{"iss":%q,"aud":"other","Aud":%q,"exp":%d,"sub":"svc"}`, issuer, audience, exp),
		"AUD alone":              fmt.Sprintf(`{"iss":%q,"AUD":%q,"exp":%d,"sub":"svc"}`, issuer, audience, exp),
		"aud repeated":           fmt.Sprintf(`{"iss":%q,"aud":"other","aud":%q,"exp":%d,"sub":"svc"}`, issuer, audience, exp),
		"Exp":                    fmt.Sprintf(`{"iss":%q,"aud":%q,"exp":1,"Exp":%d,"sub":"svc"}`, issuer, audience, exp),
		"Nbf":                    `{` + base + `,"sub":"svc","Nbf":1}`,
		"Typ":                    `{` + base + `,"sub":"svc","TYP":"Bearer"}`,
		"unknown claim repeated": `{` + base + `,"sub":"svc","x":1,"x":2}`,
		"escaped Sub":            `{` + base + `,"\u0053ub":"svc"}`,
		"escaped sub repeated":   `{` + base + `,"sub":"otro","s\u0075b":"svc"}`,
		"exp repeated":           fmt.Sprintf(`{"iss":%q,"aud":%q,"exp":1,"exp":%d,"sub":"svc"}`, issuer, audience, exp),
		"nbf repeated":           `{` + base + `,"sub":"svc","nbf":1,"nbf":2}`,
		"typ repeated":           `{` + base + `,"sub":"svc","typ":"ID","typ":"Bearer"}`,
		"not an object":          `["sub"]`,
	}
	for name, claims := range bad {
		_, err := v.Verify(context.Background(), signRaw(keyA, header, claims))
		wantInvalid(t, name, err)
	}

	// Lo mismo en la cabecera: alg, kid y typ sólo con su nombre exacto.
	badHeaders := map[string]string{
		"Alg":                  `{"alg":"none","Alg":"RS256","kid":"a"}`,
		"ALG alone":            `{"ALG":"RS256","kid":"a"}`,
		"kid repeated":         `{"alg":"RS256","kid":"z","kid":"a"}`,
		"Kid":                  `{"alg":"RS256","Kid":"a"}`,
		"Typ":                  `{"alg":"RS256","kid":"a","typ":"JWT","Typ":"other"}`,
		"kid with Kelvin sign": `{"alg":"RS256","\u212Aid":"a"}`,
		"unknown repeated":     `{"alg":"RS256","kid":"a","jku":"x","jku":"y"}`,
		"not an object":        `["alg"]`,
	}
	for name, h := range badHeaders {
		_, err := v.Verify(context.Background(), signRaw(keyA, h, good))
		wantInvalid(t, "header "+name, err)
	}
}
