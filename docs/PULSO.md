# Pulso de Karpo Go (framework)
Actualizado: 2026-12-01 · por: Orquestador Karpo Go · commit: 64ffbf6
## Hecho últimamente
- 2026-12-01 · Tag v0.2.0 (anotado, sin firma: no hay clave configurada) · 64ffbf6
- 2026-12-01 · Columnas inmutables también en la base de datos (`sqlrepo.ImmutableColumns`), integración verde en los cinco motores · PR 139
- 2026-11-30 · Licencia GPL-2.0-or-later declarada en el README · PR 138
- 2026-11-28 · El framework queda solo, separado del ERP (v0.1.0) · PR 137
## En curso
- Ninguno en este repositorio
## Falta, por orden
1. Firmar los tags (v0.1.0 y v0.2.0 son sin firma) — necesita una clave de firma configurada por Javier
2. Texto de LICENSE a GPL-2.0-or-later — el README ya lo declara; estaba previsto con el siguiente tag firmado
3. Registro de decisiones comunes (D-n, `docs/DECISIONES-COMUNES.md` del ERP) — responsabilidad que hereda el orquestador nuevo
## Espera a Javier
- Clave de firma para los tags
- Definir cómo y dónde va la extensibilidad (D-12 y D-16 fijan el qué; falta el dónde)
## Demo
- `examples/parties`: contexto completo con cambio en caliente y telemetría. `go test ./examples/...`
- Pruebas contra motores reales: `./integration/run.ps1 -Slot 70 -Down` (unos minutos)
