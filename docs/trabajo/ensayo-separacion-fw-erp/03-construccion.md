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
