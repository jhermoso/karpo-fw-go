# Notas de versión

Lo que cambia en cada etiqueta para quien importa el framework. Una etiqueta publicada no se
rehace: lo que rompe o cambia el comportamiento se dice aquí antes de etiquetar.

## v0.5.2

### Arreglo: `jwksauth` rechaza una cabecera con `crit`

RFC 7515 (sección 4.1.11) obliga a rechazar un token cuya cabecera marque como críticas extensiones
que quien verifica no entiende. El verificador no entiende ninguna: ahora un `crit` presente, con
cualquier valor (incluidos `null` y `[]`, que la norma tampoco admite), da credenciales no válidas
(401), antes de leer el JWKS. Antes se ignoraba. `Crit`, `CRIT` y un `crit` repetido se rechazan
por el criterio de nombres exactos de v0.5.1. Un token sin `crit` no cambia.

## v0.5.1

### Arreglo de seguridad: `jwksauth` lee la cabecera y los claims por su nombre exacto

`encoding/json` casa los nombres sin distinguir mayúsculas y se queda con el último repetido. Un
token firmado por el emisor configurado con `{"sub":"otro","Sub":"<sub esperado>"}`, o sólo con
`{"SUB":"<sub esperado>"}`, entraba como ese sujeto; igual con `iss`, `aud`, `exp`, `nbf`, `typ` y,
en la cabecera, `alg`, `kid` y `typ`. Afectaba a `Verify`, a `NewServiceAuthenticator` y a todo
principal enlazado por (`iss`, `sub`).

Ahora el token se rechaza (credenciales no válidas, 401) si un miembro se repite, aunque no sea un
nombre registrado, o si sólo difiere de un nombre registrado en la caja o en el plegado Unicode
(`ſub`, `Kid` con el signo Kelvin). Un token sin miembros repetidos y con los nombres registrados
exactos no cambia. Petición de Theros.

## v0.5.0

### Nuevo

- `mcp.ProtectedResource{Resource, MetadataURL, AuthorizationServers, Scopes}`: `Challenge()`
  añade `scope="a b"` al `WWW-Authenticate` de los 401 y `Metadata()` añade `scopes_supported` a
  los metadatos RFC 9728 ([MCP.md](MCP.md#scopes-anunciados-protectedresource)). Anuncia scopes;
  no los comprueba.

### Sin cambio para quien no anuncia scopes

`mcp.Challenge` y `mcp.ResourceMetadata` delegan en `ProtectedResource` sin scopes y dan los
mismos bytes que en v0.4.0. Única diferencia: `mcp.Challenge` da pánico con una URL que lleve
`"`, `\` o caracteres de control, que antes rompía la cabecera sin avisar.

## v0.4.0

### Nuevo

- `mcp.RouteHandler` admite `PATCH` y `DELETE`, y el campo opcional `Route.Mux` comprueba que el
  patrón casado es el de la ruta ([MCP.md](MCP.md)).
- `jwksauth.NewServiceAuthenticator`: principal de servicio a partir de un token del emisor, con
  el `sub` de la cuenta de servicio exigido.
- `memory.IdempotencyStore` barre las claves caducadas en `Put`, como mucho una vez por intervalo.

Ningún cambio incompatible.

## v0.3.0

### Cambio de comportamiento: `distribution.Authorize` contesta 503 cuando no puede comprobar

Afecta a **toda aplicación que monte `distribution.Authorize`**, use o no el MCP.

| Caso | Antes | Ahora |
|---|---|---|
| El autenticador devuelve un error de credenciales (`errors.Is(err, domain.ErrUnauthorized)`) | 401 con `WWW-Authenticate: Bearer` | Igual |
| El autenticador devuelve **otro** error (su fuente de claves o de usuarios no responde) | **500** con `WWW-Authenticate: Bearer` | **503** con `Retry-After: 5`, **sin** `WWW-Authenticate` |

El cuerpo del 503 es el de la autorización indeterminada (`authorization could not be
determined`); la causa no llega a quien llama y queda para `Observe`. Es el criterio que ya
seguían `authorization.Authenticators` y el resultado `Indeterminate`: una caída nunca se disfraza
de token erróneo.

Qué revisar: un cliente o una prueba que esperase un 500 en ese caso; un autenticador propio que
devuelva un error sin envolver `authz.ErrInvalidCredentials` para decir «token no válido» pasa a
dar 503 en vez de 500 (antes tampoco daba 401).

### Cambio de firma compatible: `Authorize` es variádica

`Authorize(authn, resolver, opts ...AuthorizeOption)`. Toda llamada existente compila igual; sólo
rompe a quien guarde `Authorize` como valor de función con el tipo antiguo.

### Nuevo

- `pkg/distribution/mcp`: servidor MCP de herramientas, sin estado ([MCP.md](MCP.md)).
- `pkg/distribution/jwksauth`: verificador de tokens RS256 de un emisor externo por JWKS.
- `distribution.WithChallenge`: valor de `WWW-Authenticate` de los 401.
- `distribution.WithoutObservation`: contexto que no escribe en el registro de `Observe` de la
  petición exterior.

Ninguna dependencia nueva.
