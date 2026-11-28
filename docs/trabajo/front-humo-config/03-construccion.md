# front-humo-config: construcción

Rama `fix/front-react-humo`, sobre `origin/main` 0ab9cf2. Ejecuta el plan aprobado (vuelta 3). Sólo toca
`front/react/` y esta carpeta. Las rutas son relativas a `front/react/` salvo que se diga otra cosa.

## Qué se hizo

| Fallo del humo | Arreglo | Dónde |
|---|---|---|
| 1. «Categoría de gasto» de Proveedores como caja de texto con `fixed-asset` | El normalizador hereda `kind` y `options` del homónimo cerrado de `form` (D1). Fija la reserva de `displayField` antes de heredar | `src/config/inherit-options.ts` (nuevo), `src/config/normalize.ts:1342-1345` |
| 2a. Valores crudos en las columnas de Proveedores (`category`) y Activos (`class`) | La misma herencia, en la columna | ídem |
| 2b. Instalaciones y Delimitaciones en inglés con Go | Sin código: es el backend. Evidencia añadida a B-24 | `docs/PETICIONES-BACKEND.md` |
| 2c. Puestos: «Active» crudo y filtro que no devolvía nada | La insignia, el detalle, el filtro y el árbol van sobre `status` (el identificador) con los seis estados de Go. La demo y la siembra se alinean con Go (D4) | `demo/config/entities/position.config.json`, `demo/data/dataset.mjs`, `demo/mocks/catalog-i18n.ts`, `demo/config/i18n/{es,en,ar}.json`, `scripts/seed-karpo.mjs` |
| 3. Cabecera del detalle de un proveedor con el UUID del party | Funciones puras de etiqueta de registro que resuelven el lookup del `displayField` con la caché de lookups; las usan la ficha, la fila, la paleta y las relaciones (D2) | `src/fields/record-label.ts` (nuevo), `src/fields/hooks.ts` (`useRecordLabel`), `src/detail/Sheet.tsx`, `src/grid/GridView.tsx`, `src/grid/GridRow.tsx` (vuelta 2), `src/shell/CommandPalette.tsx`, `src/detail/SheetRelations.tsx`, `src/detail/form-model.ts` (reexporta `getIn`) |
| 4. Retención «15.00» sin formato local | `withholdingRate` como `decimal` con `format: "0.00"`, `min: 0` y `max: 50` en el overlay del manifiesto. El MSW la limita a 0-50 con dos decimales, como Go (D3) | `demo/config/manifest.json`, `demo/mocks/entities.ts:775` |

Documentación: `docs/COMPATIBILIDAD-CONFIG.md` («Herencia de opciones» y la tabla regenerada con la fila
`displayField` de `src/config/compat.ts`), `docs/PETICIONES-BACKEND.md` (B-7 y B-24), `docs/LICENCIAS.md`
(regenerado por StrykerJS).

Pruebas nuevas: `src/config/inherit-options.test.ts`, `src/config/demo-humo.test.ts`,
`src/fields/record-label.test.ts`, `src/fields/record-label-hook.test.tsx`, `src/detail/record-title.test.tsx`,
`src/grid/GridRowLabel.test.tsx`, `e2e/proveedores.e2e.ts`. Cambiadas: `scripts/demo-handlers.test.mjs`,
`scripts/demo-dataset.test.mjs`, `e2e/ingles.e2e.ts`.

Herramienta de mutación: StrykerJS 10.1.1 (`@stryker-mutator/core` y `@stryker-mutator/vitest-runner`,
Apache-2.0, sólo desarrollo), con `stryker.front-humo.config.mjs` y `vitest.stryker-humo.config.ts`.
`.gitignore` ignora `reports/` y `.stryker-tmp/`, y `eslint.config.js` también.

## Pruebas que fallaron antes del arreglo

Cada una se ejecutó sobre el código sin cambiar (los ficheros de producción de `HEAD`, con las pruebas nuevas) y falló:

| Prueba | Fallo antes |
|---|---|
| `inherit-options.test.ts`: supplier detalle `category` select con 10 opciones | `expected 'text' to be 'select'` |
| ídem: supplier columna `category` select y editable | `expected 'text' to be 'select'` |
| ídem: asset columna y detalle `class` | `expected 'text' to be 'select'` |
| ídem: exactamente 4 avisos `info` de herencia | `expected [] to deeply equal [ …(4) ]` |
| ídem: entidad sin `displayField` conserva la reserva | `expected 'text' to be 'select'` |
| `record-title.test.tsx`: título con el nombre del party | sin el nombre (salía el UUID) |
| ídem: mientras carga, el nombre de la entidad sin el UUID | salía el UUID |
| ídem: si el GET falla, `row.id` | salía el UUID del party, no el id del registro |
| `GridRowLabel.test.tsx`: con caché, el nombre del party; sin caché, nunca el UUID | el nombre accesible llevaba el UUID |
| ídem (vuelta 2): sin caché ni interacción, la casilla y el menú de acciones toman el nombre del party cuando el GET se resuelve después del primer pintado | `Expected: "Plásticos Cantábrica S.A."`, `Received: "Seleccionar la fila "` (con el `GridRow.tsx` de la vuelta 1) |
| ídem (vuelta 3): sin lookup en el `displayField`, la casilla y el menú caen en `row.name` y en `row.id` | No había código antiguo que fallara (el `??` ya existía); se probó contra el mutante `&&`: `Received: "Seleccionar la fila "` |
| `demo-humo.test.ts`: retención decimal `0.00`, 0..50; formato «15,00» | `text` sin formato ni límites |
| ídem: Puestos `status` badge con los 6 ids de Go; detalle, filtro y árbol; claves en es, en y ar | no existía la columna `status` ni las claves |
| `demo-handlers.test.mjs`: retención `60`, `15.555` y `-1` rechazadas en PUT y POST | `60` y `15.555` se aceptaban |
| ídem: catálogo `position-statuses` y vacantes (4) y filtro por `Budgeted` | nombres y recuentos antiguos |
| `demo-dataset.test.mjs`: seis estados; dos `Budgeted` y uno `Pending Approval`; vacante = activo sin titular | estados antiguos |

`e2e/proveedores.e2e.ts` no se ejecutó sobre el código antiguo (habría que recompilar la demo dos veces).
Comprueba lo mismo que las pruebas de componente de arriba, que sí fallaron.

## Comandos y resultados (2026-11-28)

| Comando (en `front/react`) | Resultado |
|---|---|
| `npm run check` | Verde (vuelta 2): 110 ficheros y 1700 pruebas (unit + components), 8 ficheros y 176 pruebas de contrato, licencias, iconos, i18n, build, presupuesto (215 kB, margen 1,9 kB) y `pack:check` |
| `npm run test:e2e` | 1 fallo en la primera pasada, corregido; en verde después (ver «e2e») |
| `npx vitest run --project unit --project components --coverage` | Líneas: total 95,07 %; `src/config` 96,65 %; `src/fields` 98,95 %. `inherit-options.ts` y `record-label.ts` 100 % de líneas y ramas; `fields/hooks.ts` 96,42 % |
| `npx stryker run stryker.front-humo.config.mjs` | 176 mutantes: 176 muertos, 0 supervivientes, 0 NO COVERED, 0 TIMEOUT. Puntuación 100 % |

### Mutación: alcance y rangos

`mutate` (lista final):

- `src/config/inherit-options.ts` (73 mutantes)
- `src/fields/record-label.ts` (94)
- `src/config/normalize.ts:1344-1345`: captura de `textFallback` y bucle de avisos de herencia (8)
- `src/fields/hooks.ts:89-92`: cuerpo de `useRecordLabel` (1)

La línea `normalize.ts:1377` (`textFallback ??`) sólo cambia un identificador, que StrykerJS no muta: queda
fuera del rango, como dice el plan. Los `.tsx` de las cuatro llamadas (una llamada sin ramas nuevas a una
función ya mutada) y `demo/**` y `scripts/**` no se mutan; los cubren sus pruebas de componente, las de la
demo y el e2e.

La primera pasada dejó 6 supervivientes y 1 TIMEOUT; se resolvieron así antes de la pasada final:

| Mutante | Arreglo |
|---|---|
| `inherit-options.ts:78` `if (!canInheritChoice(column))` → `if (false)` | Prueba nueva: una columna `badge`, `number` o con opciones propias no hereda aunque `form` tenga el campo cerrado |
| `record-label.ts:40` `?? []` → `["Stryker was here"]` (equivalente en esa forma) | `displayLookupOf` reescrita: `[...detail.sections, ...(form?.sections ?? [])].flatMap(…)`. El mutante ahora rompe y lo mata la prueba sin formulario |
| `record-label.ts:15-19`, cuatro literales de `NO_LOOKUP` | La prueba de `NO_LOOKUP` compara el objeto entero |

Ningún mutante equivalente queda sin explicar.

`inPlace: true`: las pruebas leen `../angular/config/entities` y `contexts/hr/domain/wellknown.go` por ruta
relativa, que desde la copia de `.stryker-tmp` no existen. StrykerJS restaura los ficheros al acabar
(comprobado: ningún resto de instrumentación en `src/`).

### e2e

`npm run test:e2e` (primera pasada): `e2e/proveedores.e2e.ts` en verde (4 de 4).
`ingles.e2e.ts` «las insignias del organigrama (list)» falló: el listado sólo desplegaba un nivel, y los
puestos sin activar (índices 34, 39 y 44) están en el último, así que sólo se veía «Active». Se cambió la
prueba para desplegar todos los niveles (como ya hacía el diagrama). Resto: 16 ficheros en verde y 1 saltado
(184 pruebas pasan, 3 saltadas: `local.e2e.ts`, que no se ejecuta porque lanzaría su propio `karpo:local`).
Segunda pasada de `ingles.e2e.ts`, `proveedores.e2e.ts` y `organigrama.e2e.ts`: 3 ficheros, 35 pruebas, en verde.

### Humo en vivo (instancia de `karpo:local` en http://127.0.0.1:5173, modo go)

Se entró como `admin` con `.karpo-local/credenciales.json`. Resultados:

- Proveedores, cuadrícula: categoría en español («Inmovilizado (21x)», «Transportes (624)»…), retención «0,00»,
  «7,00», «15,00» y nombres de party en la columna Proveedor.
- Ficha `?mode=edit`: título «Plásticos Cantábrica S.A.» (no el UUID), selector «Categoría de gasto» con las 10
  opciones más la vacía, retención «0,00».
- Cambio de categoría a «Mercaderías (600)» y Ctrl+Intro: `PUT /api/v1/suppliers/{id}` 200 contra Go; la ficha
  vuelve a lectura con el valor nuevo. La base es un SQLite temporal y desechable.
- Activos: clase en español («Terrenos», «Construcciones»…).
- Puestos: «Activo» (la base se sembró con el `seed-karpo.mjs` antiguo: es lo esperado).
- Instalaciones: «Room», «Building», «Floor» (B-24: es lo esperado).

Incidencia: tras `npm install` (StrykerJS), el Vite en marcha servía dependencias optimizadas obsoletas
(504 «Outdated Optimize Dep», página en blanco). Se tocó `.karpo-local/vite.config.mjs`, y Vite se reinició
solo, en el mismo proceso y el mismo puerto. No se paró ni se relanzó nada.

Las capturas quedan en el directorio temporal de la sesión, no en el repositorio.

## Vuelta 2: respuesta del asesor sobre el nombre de la fila

Con la vuelta 1, el nombre accesible de la fila de un proveedor quedaba vacío hasta que algo repintara esa fila:
`GridRow` está memoizada, `env.rowLabel` sólo depende de `config` y la caché de lookups no avisa. El asesor
recomendó arreglarlo en esta rama. `GridRow` llama a `useRecordLabel(row, env.config)` y usa
`label ?? env.rowLabel(row)` en la casilla (`select.row`) y en el menú de acciones (`actions.open`):

- no añade peticiones: `resolveLookupLabel` comparte la promesa en curso por id con la celda;
- sólo repinta esa fila (estado local del gancho);
- en las entidades sin lookup en el `displayField`, `useRecordLabel` usa `NO_LOOKUP` y el efecto no hace nada;
- `labelForRowId` (`GridView.tsx`) no cambia: lee la caché en el momento del evento.

La línea nueva de `GridRow.tsx` (`:85`, `useRecordLabel(row, env.config).label ?? env.rowLabel(row)`) **sí tiene
una rama**: el `??`. La frase de la vuelta 2 que decía «una llamada sin ramas» era falsa; se corrige en la vuelta 3.

Comprobado en la vuelta 2: `npm run check` en verde (presupuesto 213,1 kB, margen 1,9 kB, sin cambio);
`npx vitest run -c vitest.e2e.config.ts e2e/proveedores.e2e.ts`, 4 de 4; y en vivo contra Go, la casilla y el
menú de acciones de las filas de Proveedores se llaman «Seleccionar la fila Plásticos Cantábrica S.A.» y
«Acciones de la fila Plásticos Cantábrica S.A.» sin tocar la fila. No se repitió la batería e2e completa ni
StrykerJS (su `mutate` no incluye `GridRow.tsx`).

## Vuelta 3: el `??` de `GridRow.tsx:85` (hallazgo del juez)

El mutante `LogicalOperator` de StrykerJS (`??` → `&&`) devolvería `env.rowLabel(row)` cuando hay etiqueta (la
misma cadena) y `undefined` cuando no la hay, en lugar de la reserva `row.name`/`row.id`. Los tres casos de
`GridRowLabel.test.tsx` usaban una entidad con lookup en el `displayField`, donde la reserva no se distingue, así
que el mutante habría sobrevivido.

- **Casos nuevos** en `src/grid/GridRowLabel.test.tsx` («sin lookup en el `displayField`», con Productos y un API de
  prueba cuya lista pone a `null` los campos dados):
  - `displayField` = `sku` nulo: la casilla (`select.row`) y el menú (`actions.open`) caen en `row.name`;
  - `displayField` = `name` nulo: caen en `row.id`.
- **Mutación, medida a mano** (no con StrykerJS: su `inPlace: true` en esta carpeta chocaría con el Vite vivo). Se
  cambió la línea 85 a `&&`, se ejecutó `npx vitest run src/grid/GridRowLabel.test.tsx` y se restauró el fichero:
  los dos casos nuevos fallan (`Expected: "Correa M10"`, `Received: "Seleccionar la fila "`; y `Expected: "<id>"`,
  `Received: "Seleccionar la fila "`), y los tres anteriores pasan. Con `??`, 5 de 5. **Mutante muerto.** Es el
  único mutante que StrykerJS genera en esa línea (no muta identificadores ni llamadas).
- **Estado de puesto como UUID, en vivo** (no bloqueaba): contra el Go local (SQLite desechable), un
  `POST /api/hr/positions` con `status` = `20000000-0000-0000-0001-000000000006` responde 201, y el `GET` devuelve
  ese `status` con `statusName` = `Budgeted`. Es lo que envía `scripts/seed-karpo.mjs`.

## Desviaciones del plan

1. **Código de estado del MSW.** El plan decía 422 para la retención fuera de rango. El motor de
   mantenimiento del MSW devuelve **400** con `errorCodes` para la validación por campo (como Go y como las demás
   entidades de la demo). La prueba exige 400 y `errorCodes.withholdingRate = ['range']`.
2. **`ingles.e2e.ts`, listado del organigrama.** Además de cambiar los conjuntos de estados (previsto), la
   prueba despliega todos los niveles (no previsto; ver «e2e»).
3. **`eslint.config.js`** ignora `.stryker-tmp/**` y `reports/**` (no previsto). Sin eso, una copia que dejó la
   primera ejecución fallida rompía `npm run lint`.
4. **Puestos en la demo.** Los tres puestos sin activar conservan el sorteo de la semilla (no se crea titular para
   ellos), así que el resto del conjunto de datos no cambia.

Ninguna desviación de los contratos DDD ni de la API pública del paquete (`src/*/index.ts` no cambia; no hay que
avisar a «Orquestador Theros»).

## Para BACKLOG.md

- **D6. Nombres de sala «truncados»** (`demo/data/dataset.mjs:335`): cosmético; corregirlo cambia nombres de
  toda la demo, pruebas e2e y capturas versionadas. Sin corregir.
- **Riesgo D1:** si Go añade un valor a `category` o `class`, se verá crudo y no pasará la validación al editar.
- **Riesgo D1:** en árabe faltan las claves `options.*` de proveedor y activo; caen al inglés.
- **Riesgo D2, visto en vivo:** el nombre accesible de la fila de un proveedor (casilla y menú de acciones) es
  genérico («Seleccionar la fila ») mientras llega la etiqueta del party (transitorio) y **para siempre si el
  `GET /api/parties/{id}` falla**, porque el DTO de proveedor no trae nombre. Desde la vuelta 2 la fila sí se
  repinta sola cuando la etiqueta llega (`GridRow` usa `useRecordLabel`). La salida de fondo es `supplierName` en
  el DTO (B-7).
- **Riesgo D2:** `createLabelBatcher`/`labelOf` (`src/api/hooks.ts`) da el valor crudo para un lookup que apunte
  a una entidad cuyo `displayField` sea a su vez un lookup (anotado en B-7).
- `src/config/demo-humo.test.ts` lee `contexts/hr/domain/wellknown.go`: depende del árbol de Go y hay que
  revisarla en la separación framework/ERP (`docs/plan/SEPARACION-FW-ERP.md`).
- La cuadrícula de Proveedores pide la etiqueta de cada party con un `GET /api/parties/{id}` por fila (visto en
  vivo: 25 peticiones). Es comportamiento anterior; lo resolvería B-7.
- Mutantes vivos en código anterior: ninguno medido (el alcance de StrykerJS es sólo el código nuevo).
- Pruebas de componentes que fallaron una vez bajo carga en `npm run check` (vistas por el juez, ajenas a la
  rama; pasan en solitario y en la ejecución con cobertura): `src/i18n/bundles.test.tsx:194` («cambiar de idioma
  carga el nuevo antes de repintar…»: esperaba «Ayuda», recibió «Help») y `src/shell/shell.test.tsx` («el selector
  de modo ofrece claro, oscuro y sistema con modern-flat»: «el tema aún no está enlazado»).
- `npm run check` no puede ejecutarse dos veces a la vez en la misma carpeta.
- `docs/FORMA-DE-TRABAJO.md` §8: StrykerJS ya está instalado; con `inPlace: true` no se ejecuta en una carpeta con
  Vite en marcha (usar un worktree aparte).
