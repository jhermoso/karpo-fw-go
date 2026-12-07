# Servidor MCP de herramientas

Qué ofrece el framework para que una aplicación sea un servidor MCP (*Model Context Protocol*):
sólo herramientas, sin estado, sobre HTTP, como servidor de recursos OAuth 2.1. Está escrito con
la biblioteca estándar: ninguna dependencia nueva.

El framework **no conoce ninguna entidad de la aplicación**: recibe herramientas ya hechas. Lo
habitual es que cada herramienta ejecute en memoria una ruta REST que ya existe, de modo que el
permiso, la validación, la unidad de trabajo y la auditoría son los de la REST y no hay una segunda
implementación que probar.

| Paquete | Qué pone |
|---|---|
| `pkg/distribution/mcp` | Protocolo (JSON-RPC sobre un `POST`), registro de herramientas, validador de argumentos, herramienta sobre una ruta, metadatos RFC 9728 |
| `pkg/distribution/jwksauth` | Verificador de tokens de acceso RS256 de un emisor externo, por JWKS |
| `pkg/distribution` | `Authorize` con desafío configurable (`WithChallenge`) y 503 cuando el autenticador no puede comprobar; `WithoutObservation` |

## Montaje

```go
registry, err := mcp.NewRegistry(
    mcp.Tool{
        Name:        "carriers_get",
        Description: "Devuelve un transportista por su identificador.",
        ReadOnly:    true,
        InputSchema: map[string]any{
            "type": "object", "additionalProperties": false, "required": []string{"id"},
            "properties": map[string]any{"id": map[string]any{"type": "string", "format": "uuid"}},
        },
        // protected es api (el *http.ServeMux de la REST) detrás de su autorización; Mux es la guarda.
        Handler: mcp.RouteHandler(mcp.Route{Method: "GET", Pattern: "/api/v1/carriers/{id}", Target: protected, Mux: api}),
    },
)
// err != nil: el catálogo está mal formado y la aplicación no debe arrancar.

metadataURL := "https://erp.example/.well-known/oauth-protected-resource/mcp"
handler := mcp.NewHandler(registry, mcp.Options{
    ServerName: "mi-aplicacion", ServerVersion: "1.0.0",
    Auth: distribution.Authorize(authenticator, resolver, distribution.WithChallenge(mcp.Challenge(metadataURL))),
})

mux.Handle("/mcp", handler) // sin método: el 405 lo da el manejador
mux.Handle("GET /.well-known/oauth-protected-resource/mcp", mcp.ResourceMetadata("https://erp.example/mcp", issuer))
```

`protected` es el `mux` de la aplicación **sin** su `Authorize`: `/mcp` ya autentica y resuelve la
autorización, y la llamada en memoria hereda ese contexto. `/mcp` debe quedar dentro de
`distribution.Correlation()` para que las herramientas lleven correlación.

## El endpoint

Un solo `POST`. La respuesta es siempre `application/json`: nunca SSE, nunca `Mcp-Session-Id`.

Orden de las comprobaciones, que es parte del contrato:

1. **Método.** Lo que no sea `POST`: 405 con `Allow: POST`. Un `GET` sin token es 405, no 401.
2. **`Origin`.** Presente y fuera de `Options.AllowedOrigins`: 403. Sin `Origin`, pasa. Con la
   lista vacía, toda petición con `Origin` se rechaza: es la protección del transporte contra
   *DNS rebinding*, no CORS (ver «Límites»).
3. **`Auth`**, si se da.
4. **Tope de cuerpo** (`Options.MaxBody`, 1 MiB por omisión): 413.
5. **JSON-RPC.**

Una notificación (mensaje sin `id`) se acepta con 202 y sin cuerpo, sin mirar su versión ni sus
cabeceras: no ejecuta nada. Un lote (array) es `-32600`.

### Dos eras en el mismo endpoint

| Era | Versiones | Métodos |
|---|---|---|
| De saludo | `2025-06-18`, `2025-11-25` | `initialize`, `notifications/initialized`, `ping`, `tools/list`, `tools/call` |
| Sin estado | `2026-07-28` | `server/discover`, `tools/list`, `tools/call` |

El servidor no guarda sesión en ninguna de las dos: `initialize` contesta y no deja nada.

**Cómo se decide la era** (una sola regla):

- `initialize` lleva su versión en `params.protocolVersion`. Si es una de las dos de saludo, se
  contesta ésa; cualquier otra, `2025-11-25`, y el cliente decide. Nunca es error, y no mira la
  cabecera.
- Cualquier otro método: la versión es la de la cabecera `MCP-Protocol-Version` o, en su falta, la
  de `params._meta["io.modelcontextprotocol/protocolVersion"]`. Sin versión: era de saludo. Una de
  las tres: su era. **Cualquier otra: HTTP 400 con `-32022`** y
  `error.data = {"supported": […las tres…], "requested": "<la pedida>"}`.
- Cabecera y `_meta` que no coinciden: 400 con `-32020`.
- La era sin estado exige la cabecera: declarar `2026-07-28` sólo en `_meta` es 400 con `-32020`.

**Era sin estado**, según el texto normativo de la revisión `2026-07-28` (`basic/versioning`,
`basic/transports/streamable-http`, `server/discover` y el esquema):

- La cabecera `Mcp-Method` repite el método y, en `tools/call`, `Mcp-Name` repite `params.name`
  (tal cual, o `=?base64?…?=`). Si faltan o no casan con el cuerpo: 400 con `-32020`.
- `params._meta` debe llevar `io.modelcontextprotocol/protocolVersion` y
  `io.modelcontextprotocol/clientCapabilities` (un objeto); si falta alguna, 400 con `-32602`.
- Se comprueba por este orden: cabeceras, método (desconocido: 404), `_meta`.
- Todo resultado lleva `resultType: "complete"` y `_meta["io.modelcontextprotocol/serverInfo"]`.
  `server/discover` y `tools/list` llevan además `ttlMs` (`Options.ListTTL`, 5 min por omisión) y
  `cacheScope`: `"private"` si el servidor tiene `Auth` (la lista es la misma para todos, pero sólo
  la ve quien se ha autenticado, así que no se comparte entre contextos de autorización) y
  `"public"` si no la tiene.
- `initialize` y `ping` no existen en esta era: `ping` con esta versión es 404.

### Errores

| Caso | Código | HTTP, era de saludo | HTTP, era sin estado |
|---|---|---|---|
| JSON mal formado | `-32700` | 400 | 400 |
| Petición inválida (lote, sin `method`, `jsonrpc` distinto de `"2.0"`, `id` que no es texto ni número) | `-32600` | 400 | 400 |
| Método desconocido | `-32601` | 200 | 404 |
| Herramienta desconocida, o `params` de `tools/call` sin `name` o con `arguments` que no es un objeto | `-32602` | 200 | 400 |
| `params` que no es un objeto, o `_meta` mal formado (en cualquier método) | `-32602` | 400 | 400 |
| Cabecera `Mcp-*` que falta o no casa | `-32020` | — | 400 |
| Versión que no se habla | `-32022` | 400 | 400 |

No son errores JSON-RPC, sino **resultados con `isError: true`**:

- **Argumentos que no cumplen el esquema.** El texto nombra cada argumento y el motivo
  (`Invalid arguments: location.postalCode: required; extra: unknown`) y `structuredContent` lleva
  `{"errors": [{"path", "reason"}]}`. No se llama al manejador.
- **Un error devuelto por el manejador o un pánico.** Quien llama ve sólo
  `Internal error. Correlation ID: <id>` y `{"correlationId": "<id>"}`; la causa va al log
  (`Options.Logger`, o `log.Default()` si no se da) con el nombre de la herramienta.

Un resultado correcto lleva `isError: false`, `structuredContent` (siempre un objeto; vacío es
`{}`) y el mismo JSON en un bloque `content` de tipo `text`.

### `tools/list`

Todas las herramientas, ordenadas por nombre, sin paginar y sin `listChanged`. Cada una con
`annotations`: `readOnlyHint`, `destructiveHint` (sólo en las que no son de sólo lectura) y
`openWorldHint: false`. Nunca `idempotentHint`.

`NewRegistry` devuelve error (no pánico) si un nombre no cumple `^[a-z][a-z0-9_]{0,63}$` o se
repite, si falta la descripción o el manejador, o si el esquema se sale del subconjunto.

## Validador de argumentos

Un subconjunto **cerrado** de JSON Schema 2020-12. Lo que no está aquí es un error de `NewRegistry`.

| Validan | Se publican sin validar |
|---|---|
| `type` (uno o lista de `string`, `integer`, `number`, `boolean`, `object`, `array`, `null`), `properties`, `required`, `additionalProperties: false`, `items`, `enum` | `title`, `description`, `format`, `pattern`, `default`, `minimum`, `maximum`, `maxItems` |

Reglas:

- La raíz es `"type": "object"`. Todo esquema declara `type`.
- Todo objeto declara `additionalProperties: false`; los objetos se pueden anidar. `required` sólo
  nombra propiedades declaradas.
- Toda lista declara `items`, de tipo primitivo (con `enum` si hace falta): no hay listas de
  objetos ni de listas.
- `enum` es una lista de textos y, opcionalmente, `null`; sólo sobre `"string"` o
  `["string", "null"]`. **Lista `null` si y sólo si el tipo admite `"null"`**: las dos mitades no
  pueden divergir.
- **Un valor `null` es válido si el tipo lo admite, y entonces no se mira nada más** (`enum`,
  `properties`, `required`, `items`): así se vacía un campo, también un objeto.
- **`enum` compara por igualdad exacta de texto:** `""` no pertenece a un `enum` que no lo liste.
- `integer` rechaza todo número escrito con parte decimal o exponente (`1.0` y `1e3` incluidos).

Motivos de rechazo: `unknown`, `required`, `type`, `enum`, con la ruta del argumento
(`location.postalCode`, `ids[2]`).

## Herramienta sobre una ruta (`RouteHandler`)

`mcp.RouteHandler(mcp.Route{Method, Pattern, Target, IdempotencyArg, Mux})` devuelve el manejador
de una herramienta que llama en memoria a `Target`. Métodos: `GET`, `POST`, `PUT`, `PATCH` y
`DELETE`.

- **Ruta.** Los argumentos que se llaman como un comodín de `Pattern` van a la ruta, escapados.
  Un comodín ausente, vacío, `.` o `..` es un resultado `isError` (motivo `type`) y no se llama a
  la ruta.
- **`GET`.** El resto va a la query: texto tal cual, número y booleano con su forma JSON, lista
  unida por comas. **Una lista vacía deja la clave presente y vacía (`?ids=`); `null` o la ausencia
  la omiten.** Un objeto, o una lista con un elemento que contiene una coma, no pueden viajar:
  `isError` con motivo `type`.
- **`DELETE`.** Como `GET`: el resto va a la query, y no lleva cuerpo.
- **`POST`, `PUT` y `PATCH`.** El resto es el cuerpo JSON, sin transformar: un `null` viaja como
  `null`.
- **`IdempotencyArg`**, si se da, viaja como cabecera `Idempotency-Key` y no en el cuerpo.
- **Contexto y cabeceras.** La petición hereda el contexto de la llamada (autorización, actor,
  correlación, idioma). De las cabeceras de la petición MCP sólo se copian `Accept-Language` y
  `X-Correlation-ID`. **`Authorization` no se copia nunca.**
- **Respuesta.** Se captura con un tope de 8 MiB. 2xx con objeto: ese objeto (un 202 con cuerpo es
  un resultado correcto); con lista: `{"items": […]}`; con otro valor: `{"value": …}`; sin cuerpo:
  `{}`. 4xx: `isError`, con el cuerpo del error como `structuredContent` y `HTTP <estado> <cuerpo>`
  como texto. 5xx, 3xx, un 2xx que no es JSON o una respuesta que pasa del tope: un error del
  manejador (isError con la correlación, y la causa al log).

Una `Route` mal formada (método que no es uno de los cinco, sin `Target`, patrón que no es una ruta
que empieza por una sola `/`, comodín que no ocupa un segmento entero, `{$}` o `{x...}`) es un
error de programación: `RouteHandler` entra en pánico al construir, como `http.ServeMux` al
registrar un patrón inválido.

**El valor de un comodín puede coincidir con una ruta literal del destino.** Una herramienta sobre
`GET /api/v1/carriers/{id}` llamada con `id: "export"` ejecutaría `GET /api/v1/carriers/export` si
esa ruta existe: el `mux` prefiere el literal. No cambia el método ni la autorización (es la de
quien llama), pero la herramienta ejecutaría una operación que nadie expuso por MCP. El esquema no
basta para evitarlo: el validador no tiene `not` ni `pattern`, y quien genera el esquema no conoce
las rutas escritas a mano del mismo `mux`.

**La guarda es `Route.Mux`:** el `*http.ServeMux` en el que la ruta está registrada como
`Method + " " + Pattern`. **Tiene que ser el mux que decide la ruta de toda petición que recibe
`Target`:** si `Target` tiene otro mux por encima con rutas propias (un `parent.Handle("/api/", api)`
con un literal en `parent`), o reescribe la ruta (`StripPrefix`), la guarda no ve lo que se ejecuta.
Con él:

- antes de llamar a `Target`, `RouteHandler` pregunta a `Mux.Handler(r)` qué patrón casa; si no es
  exactamente el de la ruta (un literal, otro patrón o ninguno), el resultado es el 404 del
  framework (`isError`, `HTTP 404 …`) y **no se ejecuta ninguna ruta**;
- al construir, entra en pánico si el `mux` no tiene la ruta registrada tal cual (con método, sin
  host, con los mismos nombres de comodín y la misma grafía: un literal escapado en el registro,
  `caf%C3%A9`, no es `café`; los espacios entre método y ruta sí dan igual) o si el patrón no es
  una ruta limpia (segmento vacío, `.` o `..`). Por eso las herramientas se construyen **después**
  de registrar las rutas REST en el `mux`. Una ruta literal registrada más tarde sí se detecta: la
  comprobación se repite en cada llamada.

Se pasa el `mux` aparte y no se deduce de `Target` porque `Target` suele estar envuelto
(`Authorize`, trazas): deducirlo dejaría la guarda sin efecto y sin aviso. Es opcional para no
romper a quien ya usa `Route`; **una aplicación debe darlo siempre**. La ruta que construye
`RouteHandler` está siempre limpia (los comodines van escapados; `.` y `..` se rechazan), así que
una barra final o un `..` no se pueden colar desde los argumentos.

### Observación

La petición en memoria **no escribe en el registro de `distribution.Observe` de la petición
exterior** (`distribution.WithoutObservation`): una ruta interna que conteste 404 no cambia el
patrón, el estado ni el error que se anotan para `POST /mcp`, que se observa con su propio patrón
y su estado (200).

El fallo interno no se pierde: un 4xx está en el resultado `isError`, y un 5xx queda en el log de
`Options.Logger` con la herramienta y la correlación. No se usa `RecordError` sobre la petición
exterior porque `Observe` sólo escribe la causa de las respuestas 5xx, y `/mcp` responde 200.

`/mcp` no dice su patrón por sí mismo: para que la línea de `Observe` lleve `route: /mcp` detrás de
otros middlewares hace falta `distribution.ObserveRoutes(mux)`, como en cualquier manejador que no
responde con `Respond` o `WriteError`.

## Autenticación

### `Authorize`

`distribution.Authorize(authn, resolver, opts...)`:

- `WithChallenge(valor)` fija la cabecera `WWW-Authenticate` de los 401 (por omisión, `Bearer`).
  `mcp.Challenge(url)` da `Bearer resource_metadata="<url>"`; para anunciar scopes,
  `mcp.ProtectedResource.Challenge()` (abajo).
- Si el autenticador falla **sin** que sea un error de credenciales
  (`errors.Is(err, domain.ErrUnauthorized)` es falso: su fuente de claves o de usuarios no
  responde), la respuesta es **503 con `Retry-After: 5` y sin `WWW-Authenticate`**, con el mismo
  cuerpo que una autorización indeterminada, y la causa queda para `Observe`. Antes era 500 con
  `WWW-Authenticate: Bearer`, que un cliente OAuth lee como «vuelve a autenticarte».

Como `Authorize` resuelve la autorización una vez por petición HTTP, antes del JSON-RPC, una
autorización denegada o indeterminada en `/mcp` es un 403 o un 503 HTTP, no un resultado `isError`.

### Metadatos del recurso (RFC 9728)

`mcp.ResourceMetadata(resource, authorizationServers...)` sirve
`{"resource", "authorization_servers", "bearer_methods_supported": ["header"]}` con
`Cache-Control: public, max-age=300`. Quien monta decide las rutas.

#### Scopes anunciados (`ProtectedResource`)

`mcp.ProtectedResource{Resource, MetadataURL, AuthorizationServers, Scopes}` describe el recurso una
sola vez. Así el desafío del 401 y los metadatos no pueden anunciar listas distintas:

```go
pr := mcp.ProtectedResource{
    Resource:             "https://erp.example/mcp",
    MetadataURL:          "https://erp.example/.well-known/oauth-protected-resource/mcp",
    AuthorizationServers: []string{issuer},
    Scopes:               []string{"karpo-mcp"},
}
auth := distribution.Authorize(authenticator, resolver, distribution.WithChallenge(pr.Challenge()))
mux.Handle("GET /.well-known/oauth-protected-resource/mcp", pr.Metadata())
```

- `pr.Challenge()` da `Bearer resource_metadata="<url>", scope="karpo-mcp"` (RFC 6750, sección 3);
  con varios scopes, separados por un espacio.
- `pr.Metadata()` añade `"scopes_supported": ["karpo-mcp"]` a los metadatos.
- **Sin scopes** (`nil` o vacía), los dos dan los mismos bytes que `mcp.Challenge` y
  `mcp.ResourceMetadata`, que ahora delegan en `ProtectedResource`. No aparece
  `"scopes_supported": []`.
- Un scope que no sea un `scope-token` (RFC 6749, sección 3.3: ASCII visible sin espacio, `"` ni
  `\`), o uno repetido, provoca un **pánico** en `Challenge` y `Metadata`, igual que una ruta mal
  formada en `RouteHandler`. Así un scope no válido nunca llega a la cabecera.
- `Challenge` también da pánico si `MetadataURL` lleva `"`, `\` o caracteres de control (una URL
  válida no los lleva). Antes esa URL rompía la cabecera sin avisar.
- El orden de `Scopes` se conserva en la cabecera y en el JSON.
- El cuerpo de `Metadata` se fija al llamarla: cambiar la lista después no lo cambia.
- **Anunciar no es exigir.** El framework no comprueba el scope del token ni contesta
  `insufficient_scope`. Sirve para que un cliente MCP que sigue la norma pida el scope, por ejemplo
  uno opcional del que el servidor de autorización saca la audiencia del token.

### Verificador JWKS (`jwksauth`)

`jwksauth.New(Config{Issuer, Audience, JWKSURL, …})` y `Verify(ctx, token)` devuelven **sólo**
(emisor, sujeto). Asociar esa identidad a un usuario es cosa de la aplicación; a un principal de
servicio, de `ServiceAuthenticator` (abajo).

1. **Algoritmo fijo `RS256`.** `none`, `HS*` (incluido un HS256 firmado con la clave pública) y
   cualquier otro se rechazan antes de leer el JWKS.
2. **Clave por `kid`, sólo del `JWKSURL` configurado.** `jku`, `jwk` y `x5u` de la cabecera se
   ignoran. Sólo `kty: RSA`, `use: sig` si viene, `alg: RS256` si viene, módulo de 2048 bits o más.
   Una cabecera con `crit` (RFC 7515, sección 4.1.11) se rechaza, con cualquier valor: el
   verificador no entiende ninguna extensión crítica (desde v0.5.2).
   El cliente por omisión no sigue redirecciones.
3. **Claims.** `iss` exacto; `aud` (texto o lista) contiene `Audience`; `exp` obligatorio; `nbf` si
   viene; desfase acotado por `Skew` (1 min); `sub` no vacío.
   **Nombres exactos** (desde v0.5.1): en la cabecera y en los claims, un miembro repetido, o uno
   que sólo difiere de un nombre registrado (`alg`, `kid`, `typ`; `iss`, `sub`, `aud`, `exp`,
   `nbf`, `typ`) en mayúsculas o en el plegado Unicode (`Sub`, `SUB`, `ſub`), rechaza el token
   aunque esté bien firmado. `encoding/json` los habría leído como el nombre registrado. Los
   claims desconocidos siguen valiendo con cualquier caja.
4. **Caché de claves.** Ante un `kid` desconocido, una lectura del JWKS como mucho cada
   `MinRefresh` (1 min); una lectura correcta sustituye el conjunto entero. Tiempo límite de 5 s;
   respuesta de 1 MiB como mucho; `JWKSURL` con `https`, o `http` sólo hacia `127.0.0.1`, `[::1]` o
   `localhost`.
5. **Sólo tokens de acceso.** Se rechaza una cabecera `typ` presente y distinta de `JWT`, `at+jwt`
   o `application/at+jwt`, y un claim `typ` presente y distinto de `Bearer`.
6. **Falla cerrado y lo dice.** JWKS inalcanzable o con una respuesta no válida, y sin clave en
   caché para ese `kid`: un error que cumple `errors.Is(err, jwksauth.ErrUnavailable)` (con
   `Authorize`, 503). Todo rechazo del token en sí: un error que envuelve
   `authz.ErrInvalidCredentials` (401). Sin token: `authz.ErrNoCredentials`.

Con la clave en caché, una caída del emisor no se nota. Una rotación de claves durante la caída
sí: 503 hasta que vuelva. No hay introspección: un token no se puede revocar antes de su `exp`.

El JWKS lo lee una sola gorrutina, con su propio plazo y sin el cerrojo cogido: un emisor lento no
hace esperar a quien tiene su clave en caché, y una petición cancelada a media lectura no deja a
las demás sin claves.

**La caché no caduca por tiempo:** sólo se vuelve a leer el JWKS cuando llega un `kid`
desconocido. Si el emisor retira una clave sin publicar otra, sus tokens siguen valiendo en este
proceso hasta que llegue un `kid` nuevo o se reinicie. `exp` y `nbf` se comparan en segundos, sin
desbordamiento: un `exp` enorme («no caduca») vale, y un `nbf` enorme se rechaza.

### Principal de servicio (`jwksauth.ServiceAuthenticator`)

`jwksauth.NewServiceAuthenticator(v.Verify, ServiceConfig{TokenSubject, Subject, Name})` es un
`authz.Authenticator` para los tokens de una cuenta de servicio (por ejemplo, la de un cliente con
*client credentials* en Keycloak):

- Si el verificador falla, devuelve **su error tal cual**: `Authorize` contesta 401 o 503 según sea.
- Si el token vale y su `sub` es **exactamente** `TokenSubject`, devuelve
  `authz.Principal{Subject, Name, Kind: authz.Service}`. Los permisos no son suyos: los da el
  resolutor (`authorization.Options{ServicePrincipals: …}`).
- Un token válido con otro `sub` es `authz.ErrInvalidCredentials` (401).

`TokenSubject` es obligatorio y no admite espacios alrededor; un `Subject` cero o un `Name` vacío
también son error al construir. El mismo emisor y la misma audiencia pueden firmar los tokens de
las personas, y sin esa comprobación cualquiera de ellos tendría los permisos del servicio: no hay
forma de aceptar cualquier sujeto. Un autenticador es una cuenta de servicio.

## Límites

- **Sin clientes MCP de navegador.** `distribution.CORSOrigins` no admite en la consulta previa
  las cabeceras `MCP-Protocol-Version`, `Mcp-Method` ni `Mcp-Name`, ni expone `WWW-Authenticate`.
- Sin recursos, *prompts*, SSE, suscripciones, paginación ni introspección RFC 7662.
- `2024-11-05` no se habla.

Cada revisión nueva del protocolo es trabajo de este paquete. Sus tipos están aislados
(`protocol.go`, `legacy.go`, `stateless.go`): quien registra herramientas sólo ve `Tool`, `Call`,
`Result` y `Route`, así que cambiar a un SDK no le afectaría.
