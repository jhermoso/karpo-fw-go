# Pulso de Karpo Go (framework)
Actualizado: 2026-12-07 · por: Orquestador Karpo Go · commit: 73b0cb0
## Hecho últimamente
- 2026-12-06 · Tag v0.5.0: `mcp.ProtectedResource` anuncia scopes en el 401 y en los metadatos (petición de Theros) · PR 147
- 2026-12-06 · Tag v0.4.0: `RouteHandler` con PATCH, DELETE y guarda `Route.Mux` · PR 144; `jwksauth.NewServiceAuthenticator` (principal de servicio con `sub` exigido) · PR 145; barrido del almacén de idempotencia en memoria · PR 146
- 2026-12-06 · Lo común de la guarda pasa a la de usuario; aquí queda lo propio · PR 143
- 2026-12-03 · `/fusionar` es el sí de Javier para fusionar (D-166) · PR 142
- 2026-12-03 · Tag v0.3.0: servidor MCP sin estado (`pkg/distribution/mcp`), verificador JWKS y `Authorize` con 503 cuando no puede comprobar · PR 141
- 2026-12-01 · Tag v0.2.0 · 64ffbf6; columnas inmutables en la base de datos (`sqlrepo.ImmutableColumns`) · PR 139
## En curso
- Ninguno en este repositorio
## Falta, por orden
1. Firmar los tags (de v0.1.0 a v0.5.0 son anotados sin firma) — necesita la clave de Javier
2. Texto de LICENSE a GPL-2.0-or-later — el README ya lo declara; previsto con el primer tag firmado
3. Registro de decisiones comunes (D-n, `docs/DECISIONES-COMUNES.md` del ERP) — responsabilidad que hereda el orquestador nuevo
## Espera a Javier
- Clave de firma para los tags
- Definir dónde va la extensibilidad (D-12 y D-16 fijan el qué; `docs/EXTENSIBILIDAD.md` sigue sin implementar)
## Avisos
- Los cambios de la API pública se anuncian en `docs/NOTAS-DE-VERSION.md` (ya recoge v0.4.0 y v0.5.0); se avisa a Theros y al ERP con cada etiqueta
- CI de GitHub sigue bloqueada: se fusiona con las pruebas locales en verde y una revisión independiente
## Demo
- `examples/parties`: contexto completo con cambio en caliente y telemetría. `go test ./examples/...`
- Pruebas contra motores reales: `./integration/run.ps1 -Slot 70 -Down` (unos minutos)
