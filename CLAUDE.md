# CLAUDE.md — Karpo Go, el framework

## Qué es

`jhermoso/karpo-fw-go` (público, GPL v2 o posterior): **sólo el framework** de Karpo en Go, sobre
DDD, arquitectura limpia y CQRS. El ERP es otro repositorio, privado, que lo importa por `go.mod`.
Diseño: `docs/ARQUITECTURA.md`. Reglas de `pkg/` en `pkg/CLAUDE.md`; pruebas contra servidores
reales en `integration/CLAUDE.md`.

## Reglas fijas

- **Otros repositorios** (ERP, Karpo C#, Theros) **sólo se leen**: un cambio allí se pide a su
  sesión de orquestación.
- **La API pública de `pkg/` tiene versiones.** Un cambio que rompe a quien importa exige versión
  nueva, y una etiqueta publicada no se rehace. Lo que cambia se anota en
  `docs/NOTAS-DE-VERSION.md` antes de etiquetar, y se avisa al ERP y a Theros.
- **Git.** La historia se reescribió: las ramas salen de `origin/main` (`feat/…`, `fix/…`,
  `docs/…`) y nunca se empuja un commit antiguo (el hook lo comprueba). Una rama y una PR por
  tarea; los arreglos, en commits nuevos. A `main` no se empuja. Nunca `--no-verify`; `--force`
  sólo si Javier lo pide.
- **Fusionar** es de la sesión de orquestación, con las pruebas locales en verde y una revisión
  independiente final sin bloqueos. Un carril (sesión de una tarea, con su rama) no fusiona, salvo
  que Javier teclee `/fusionar` en él: entonces fusiona con esas condiciones y avisa a la
  orquestación (D-166).
- **Nombres.** El repositorio es público: el ERP original se llama **Trench**, y los nombres
  reales de terceros no se escriben en ningún fichero, commit ni PR (en el chat, sí).
- **Datos.** Sólo bases desechables: SQLite temporal y los contenedores de `integration/`. Nunca
  una base viva.
- **Código.**
  - El framework no depende de drivers; sólo los importa `integration/`.
  - Ninguna dependencia nueva sin el visto bueno de Javier.
  - `pkg/domain` es puro (lo comprueba `pkg/testing/archtest`).
  - Ningún secreto en código ni en configuración.
  - La solución más sencilla que cumpla; las dudas de diseño, antes de escribir código.
- **Idioma.** Documentación, comentarios, commits y PR en español; identificadores y pruebas en
  inglés.

## Comprobar

```
go build ./... && go vet ./... && go test -count=1 ./...
cd integration && go vet ./...
```

- **Formato:** `gofmt -l` sobre los `.go` cambiados. El checkout tiene CRLF; en Bash,
  `tr -d '\r' < f | gofmt -l`.
- **Persistencia o dialectos:** la suite de `integration/` en un slot propio, en segundo plano.
- **Sólo documentación:** que ningún enlace relativo apunte a un fichero que no existe.
- **El hook** `.claude/hooks/guard.ps1`: si se cambia, sus casos tienen que pasar
  (`pwsh -NoProfile -File .claude/hooks/guard.tests.ps1`).
- **Windows:** un comando de PowerShell con `//` al principio de una línea se bloquea. El código
  Go se escribe con las herramientas de edición.

## Cómo informar a Javier

- **Siempre en español**, también lo que un subagente o una herramienta dijo en inglés.
- Corto: primero el resultado; después, lo que no se ha ejecutado o comprobado.
- Al cerrar una tarea:
  - **un comando** que él pueda ejecutar y lo que debería ver;
  - tras una línea de guiones, un resumen: hecho, problemas, decisiones de Javier y próximos pasos.
- Como mucho tres decisiones por mensaje, sólo de producto o irreversibles.
- Un término de una herramienta ajena se explica en una frase, con un ejemplo.
