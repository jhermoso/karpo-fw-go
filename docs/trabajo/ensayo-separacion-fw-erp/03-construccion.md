# Construcción: tarea B (guion de la separación)

**Rama**: `feat/guion-separacion` · **Rol**: constructor · **Parte de**: `02-plan.md` §5.4–5.6 y el arbitraje.

## Qué hay

- `scripts/ensayo-separacion.sh [ref] [dir]`: filtrado, contraprueba de rutas, commit posterior en cada
  clon, etiqueta local `v0.1.0`, cuatro drivers tras `tidy`, guarda en los dos clones (con `origin`
  puesto), nombres sobre la historia del framework, y build/vet/test del framework, del ERP con
  `replace` y del ERP con la etiqueta. Comprueba que su propio texto no lleva órdenes sobre un remoto.
- `scripts/separacion/fw-paths.txt` y `erp-out.txt`: las listas de rutas.
- `.claude/hooks/banned-names.ps1` (cargado por `guard.ps1`) y `scripts/comprobar-nombres.ps1`.
- `guard.ps1` con `$ownRepo` y `$fwModule`; sin cambio de comportamiento (77 casos, 0 mal en un clon
  con `origin` a `karpo-fw-go`, igual que `origin/main`).
- `scripts/.gitattributes`: `*.sh` con LF, para que bash lo lea en un checkout con `autocrlf`.

## Desviaciones del plan

1. `.claude/settings.json` del framework: si C no lo deja en `scripts/separacion/fw/`, se copia el
   actual (sólo tiene el hook).
2. En `fwpub` se quita también el caso «reescribir el registro sin una fila»: lee
   `docs/DECISIONES-COMUNES.md`, que se queda en el ERP. La regla sigue en la guarda.
3. La tarea A no creó `host/archtest_erp_test.go` ni `parties_helpers_test.go`: las reglas del ERP están
   en `contexts/archrules` y leen el módulo de `go.mod`, así que el guion sólo cambia `const e` en las
   24 pruebas. `parties_helpers_test.go` sigue en `fw-paths.txt` por si aparece; hoy no existe.
4. `cmd/karpo-postgres` y `cmd/karpo-smoke-postgres` tienen `go.mod` propio con `replace` a la raíz;
   el guion no los toca y en el ERP quedan por revisar (no entran en `go build ./...` de la raíz).

## Salida del guion (últimas 40 líneas)

```
ok  	github.com/jhermoso/karpo-erp-go/contexts/purchases	7.345s
?   	github.com/jhermoso/karpo-erp-go/contexts/purchases/application	[no test files]
?   	github.com/jhermoso/karpo-erp-go/contexts/purchases/contracts	[no test files]
ok  	github.com/jhermoso/karpo-erp-go/contexts/purchases/domain	1.237s
?   	github.com/jhermoso/karpo-erp-go/contexts/purchases/infrastructure	[no test files]
ok  	github.com/jhermoso/karpo-erp-go/contexts/receivables	10.386s
?   	github.com/jhermoso/karpo-erp-go/contexts/receivables/application	[no test files]
?   	github.com/jhermoso/karpo-erp-go/contexts/receivables/contracts	[no test files]
ok  	github.com/jhermoso/karpo-erp-go/contexts/receivables/domain	1.070s
?   	github.com/jhermoso/karpo-erp-go/contexts/receivables/infrastructure	[no test files]
ok  	github.com/jhermoso/karpo-erp-go/contexts/security	12.109s
?   	github.com/jhermoso/karpo-erp-go/contexts/security/application	[no test files]
?   	github.com/jhermoso/karpo-erp-go/contexts/security/contracts	[no test files]
?   	github.com/jhermoso/karpo-erp-go/contexts/security/distribution	[no test files]
ok  	github.com/jhermoso/karpo-erp-go/contexts/security/domain	0.712s
ok  	github.com/jhermoso/karpo-erp-go/contexts/security/infrastructure	2.453s
?   	github.com/jhermoso/karpo-erp-go/contexts/security/infrastructure/securityconformance	[no test files]
ok  	github.com/jhermoso/karpo-erp-go/contexts/shipments	3.296s
?   	github.com/jhermoso/karpo-erp-go/contexts/shipments/application	[no test files]
?   	github.com/jhermoso/karpo-erp-go/contexts/shipments/contracts	[no test files]
ok  	github.com/jhermoso/karpo-erp-go/contexts/shipments/domain	0.727s
?   	github.com/jhermoso/karpo-erp-go/contexts/shipments/infrastructure	[no test files]
ok  	github.com/jhermoso/karpo-erp-go/contexts/treasury	6.368s
?   	github.com/jhermoso/karpo-erp-go/contexts/treasury/application	[no test files]
?   	github.com/jhermoso/karpo-erp-go/contexts/treasury/contracts	[no test files]
ok  	github.com/jhermoso/karpo-erp-go/contexts/treasury/domain	1.184s
?   	github.com/jhermoso/karpo-erp-go/contexts/treasury/infrastructure	[no test files]
ok  	github.com/jhermoso/karpo-erp-go/contexts/work	5.863s
?   	github.com/jhermoso/karpo-erp-go/contexts/work/application	[no test files]
?   	github.com/jhermoso/karpo-erp-go/contexts/work/contracts	[no test files]
ok  	github.com/jhermoso/karpo-erp-go/contexts/work/domain	1.131s
?   	github.com/jhermoso/karpo-erp-go/contexts/work/infrastructure	[no test files]
ok  	github.com/jhermoso/karpo-erp-go/contracts/billing	1.346s
ok  	github.com/jhermoso/karpo-erp-go/e2e	1.527s
ok  	github.com/jhermoso/karpo-erp-go/host	67.679s
ok  	github.com/jhermoso/karpo-erp-go/host/mailbox	4.075s
ok  	github.com/jhermoso/karpo-erp-go/host/serve	2.477s
ok  	github.com/jhermoso/karpo-erp-go/tools/geo/join	0.857s

SEPARACION OK fw=d44c286e9f30aa2283bb115dd3ed8c87d2aa1897 erp=1c2179a31042d003e49dfde218cf355f379f9db9
```

## Segunda vuelta: los tres bloqueantes del juez

1. Las listas `go build && go vet && go test` van en líneas separadas: con `set -e` ya aborta cualquiera.
2. `cmd/karpo-postgres` y `cmd/karpo-smoke-postgres` en el ERP: `require karpo-fw-go v0.1.0` y
   `karpo-erp-go v0.0.0` con `replace` de `karpo-erp-go` a `../../`, más `tidy` con la etiqueta. En la
   copia con `replace` también va el framework (`../../../fwpub`). El guion los compila en las dos
   copias; el de smoke con `-tags smoke`.
3. `fw-paths.txt` añade `docs/LENGUAJE-UBICUO.md` e `integration/CLAUDE.md` (ningún nombre vetado,
   ninguna ruta del ERP). **No añade** `docs/AUTORIZACION.md` (enlaza `SEGURIDAD.md` y `PARTIES.md`,
   del ERP) ni `docs/APROBACIONES.md` (enlaza `DECISIONES-COMUNES.md` y cita `host/`, `front/` y
   `contracts/`): lo decide el orquestador. El guion comprueba ahora que todo enlace relativo `.md`
   de `README.md` y `CLAUDE.md` de `fwpub` existe.

Prueba con los textos reales (merge local de `origin/docs/textos-separacion` en una rama temporal, sin
empujar). Con este `fw-paths.txt` el guion se para, como debe, porque el README del framework enlaza esos dos:

```
== Este guion no lleva órdenes sobre un remoto
== Clones y filtrado
== Ninguna ruta del ERP en la historia del framework (con contraprueba)
== Framework: commit posterior al filtrado
== Framework: build, vet y test; vet de integration/
== Framework: los enlaces .md de README.md y CLAUDE.md existen
enlace roto en README.md: docs/AUTORIZACION.md
```

Con esos dos ficheros añadidos sólo en el árbol de trabajo (sin commit), el guion llega al final:

```
ok  	github.com/jhermoso/karpo-erp-go/contexts/purchases	5.021s
?   	github.com/jhermoso/karpo-erp-go/contexts/purchases/application	[no test files]
?   	github.com/jhermoso/karpo-erp-go/contexts/purchases/contracts	[no test files]
ok  	github.com/jhermoso/karpo-erp-go/contexts/purchases/domain	1.508s
?   	github.com/jhermoso/karpo-erp-go/contexts/purchases/infrastructure	[no test files]
ok  	github.com/jhermoso/karpo-erp-go/contexts/receivables	5.651s
?   	github.com/jhermoso/karpo-erp-go/contexts/receivables/application	[no test files]
?   	github.com/jhermoso/karpo-erp-go/contexts/receivables/contracts	[no test files]
ok  	github.com/jhermoso/karpo-erp-go/contexts/receivables/domain	1.244s
?   	github.com/jhermoso/karpo-erp-go/contexts/receivables/infrastructure	[no test files]
ok  	github.com/jhermoso/karpo-erp-go/contexts/security	9.113s
?   	github.com/jhermoso/karpo-erp-go/contexts/security/application	[no test files]
?   	github.com/jhermoso/karpo-erp-go/contexts/security/contracts	[no test files]
?   	github.com/jhermoso/karpo-erp-go/contexts/security/distribution	[no test files]
ok  	github.com/jhermoso/karpo-erp-go/contexts/security/domain	1.094s
ok  	github.com/jhermoso/karpo-erp-go/contexts/security/infrastructure	1.705s
?   	github.com/jhermoso/karpo-erp-go/contexts/security/infrastructure/securityconformance	[no test files]
ok  	github.com/jhermoso/karpo-erp-go/contexts/shipments	2.619s
?   	github.com/jhermoso/karpo-erp-go/contexts/shipments/application	[no test files]
?   	github.com/jhermoso/karpo-erp-go/contexts/shipments/contracts	[no test files]
ok  	github.com/jhermoso/karpo-erp-go/contexts/shipments/domain	1.138s
?   	github.com/jhermoso/karpo-erp-go/contexts/shipments/infrastructure	[no test files]
ok  	github.com/jhermoso/karpo-erp-go/contexts/treasury	2.925s
?   	github.com/jhermoso/karpo-erp-go/contexts/treasury/application	[no test files]
?   	github.com/jhermoso/karpo-erp-go/contexts/treasury/contracts	[no test files]
ok  	github.com/jhermoso/karpo-erp-go/contexts/treasury/domain	1.084s
?   	github.com/jhermoso/karpo-erp-go/contexts/treasury/infrastructure	[no test files]
ok  	github.com/jhermoso/karpo-erp-go/contexts/work	2.605s
?   	github.com/jhermoso/karpo-erp-go/contexts/work/application	[no test files]
?   	github.com/jhermoso/karpo-erp-go/contexts/work/contracts	[no test files]
ok  	github.com/jhermoso/karpo-erp-go/contexts/work/domain	0.786s
?   	github.com/jhermoso/karpo-erp-go/contexts/work/infrastructure	[no test files]
ok  	github.com/jhermoso/karpo-erp-go/contracts/billing	1.269s
ok  	github.com/jhermoso/karpo-erp-go/e2e	1.361s
ok  	github.com/jhermoso/karpo-erp-go/host	40.078s
ok  	github.com/jhermoso/karpo-erp-go/host/mailbox	2.570s
ok  	github.com/jhermoso/karpo-erp-go/host/serve	2.351s
ok  	github.com/jhermoso/karpo-erp-go/tools/geo/join	0.819s

SEPARACION OK fw=d64c4b99ad7e1b84ec85583c70cac1763d3ec003 erp=b50fbb9c2b8a0011b429eebb2f205f78943d5fca
```
