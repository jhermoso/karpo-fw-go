## analista

- Fallos 1 y 2a (opciones que sólo están en `form`): ¿se corrige en general en el normalizador, ampliando la herencia M-8 de `src/config/normalize.ts:1106-1135` para que un campo o columna `text` sin opciones herede `kind` y `options` del campo con el mismo `field` (form → detail → columna, y badgeMap de la columna → detail), o por entidad con el `overlay` en línea de `demo/config/manifest.json`? Karpo C# (Angular) no hereda, y el encargo no deja tocar `front/angular/config`.
- Si se hereda: ¿qué tipo toma una columna de la cuadrícula que hereda opciones, `select` (texto) o `badge` (con tono)? ¿Y un campo heredado en el detalle que en la configuración es `editable: true` y `type: text` (Proveedores `category`): pasa a selector en la edición?
- Fallo 2b (`typeName` de instalaciones y delimitaciones en inglés, que vienen de Go): ¿se queda sólo como petición al backend B-24, o el front pone además una traducción provisional por identificador fijo (`type`), con el riesgo de duplicar el catálogo de Go?
- Fallo 2c (puestos): ¿se cambian el conjunto de datos de la demo (`demo/data/dataset.mjs:727-732`) y `demo/config/entities/position.config.json` al catálogo real de Go (Active, Inactive, Vacant, Frozen, PendingApproval, Budgeted; identificadores `20000000-0000-0000-0001-00000000000n`), con `badgeMap` y filtro sobre `status` (el identificador) y claves nuevas en es, en y ar? Es lo que arregla el filtro, que hoy no devuelve nada contra Go. ¿O se mantienen los estados en español de la demo?
- Fallo 3 (título con `displayField` que es una clave ajena): ¿se resuelve sólo en la cabecera de la ficha (`src/detail/Sheet.tsx:470`) o también en `SheetRelations.tsx:81/145`, en la etiqueta de la fila para lectores de pantalla (`GridView.tsx:373`), en `CommandPalette.tsx:214` y en `labelOf` de `src/api/hooks.ts:114`, que afecta a cualquier lookup que apunte a esta entidad?
- Fallo 4: ¿`withholdingRate` se declara `decimal` con formato de 2 decimales o `percentage` (que añade «%» cuando la etiqueta ya dice «Retención (%)»)? ¿Se arregla en el `overlay` en línea del manifiesto?

Respuestas del asesor a las consultas del analista de «front-humo-config». He leído el repositorio (worktree humo-front, 0ab9cf2); no he ejecutado la aplicación ni las pruebas. Las rutas son relativas a C:/Git/Paranoia/Karpo.Fw.Go/.claude/worktrees/humo-front/.

## 1. Fallos 1 y 2a: herencia general en el normalizador, no entidad por entidad

**Recomendación:** ampliar la herencia M-8 (`front/react/src/config/normalize.ts:1106-1135`), con una regla estrecha.

Regla propuesta:
- Hereda sólo un campo o columna cuyo tipo normalizado es `text`, sin `options` propias y sin `lookup`.
- La fuente es el campo con el mismo `field` que sí tiene opciones cerradas (`select` o `badge` con `options`).
- Orden de fuentes: `form` → `detail` → columna. Para una columna: `form`, y si no, `detail`.
- Se copian `kind` y `options` con `structuredClone`, y se avisa con `info`, como hace M-8.
- Tiene que ejecutarse antes de derivar `column.editable` (`normalize.ts:1343-1363`), porque esa derivación mira `column.kind`.

Lo que sé con seguridad:
- La causa está en la configuración de Go. En `front/angular/config/entities/purchases/supplier.config.json`, `category` es `select` con 10 opciones sólo en `form`; en `grid.columns` y en `detail.sections` es `type: text`.
- A Activos `class` le pasa lo mismo: columna `text` (`asset.config.json:174`) y detalle `text` (`:282`), con el `select` sólo en `form` (`:55`).
- Productos funciona porque `product.config.json` repite el `badgeMap` en la columna (`:67-75`) y las `options` en el detalle (`:141-149`).
- La herencia corre después de fundir los overlays, así que los `labelKey` de `demo/config/overlays/supplier.i18n.json` (que sólo están en `form`) llegan sin tocar nada más.
- La regla «sólo `text`» deja fuera `blocked` de Proveedores, que es `checkbox` en el detalle y `badge` en la columna.

Mi opinión:
- No es inventar semántica frente a Angular. Angular edita con `form` (`editType: direct`, `editTitle: "Editar proveedor"`), que sí tiene el selector. React edita en el detalle, y por eso tiene que tomar del formulario lo que el detalle no repite.
- Arreglarlo con el overlay en línea del manifiesto obligaría a copiar 10 opciones por tres sitios y por cada entidad, y volvería a fallar con la siguiente configuración de Go o de Theros.
- La herencia de badgeMap de columna → detalle yo no la añadiría sin un caso confirmado en el humo. El de Puestos es configuración propia de la demo y se corrige en su JSON.
- Tampoco ampliaría ahora a `lookup`: el manifiesto ya lo declara por superficie y no es un fallo del encargo.

Hay que actualizar `src/config/compat.ts` (la nota de herencia) y las pruebas `normalize.test.ts` y `scripts/demo-config.test.mjs`.

## 2. Tipo de lo heredado

**Columna que hereda opciones: `select`, no `badge`.**
- Seguro: `SelectViewer` (`src/fields/viewers.tsx:82`) pinta la etiqueta de la opción como texto; `BadgeViewer` (`:93`) pinta una píldora con `option.tone`. Las opciones que vienen de `form` no traen tono.
- Opinión: diez categorías de gasto como píldoras neutras son ruido. `badge` queda para la columna que declara su propio `badgeMap`, como hoy.
- A comprobar por el analista: qué pinta `SelectViewer` con un valor que no está en las opciones. Debe ser el valor crudo, no vacío; conviene una prueba.

**Campo del detalle `editable: true` y `type: text` (Proveedores `category`): sí pasa a selector en la edición.** Ése es el arreglo del fallo 1.
- Efecto derivado, seguro por el código: la columna deja de ser `text`, y como `normalize.ts:1362` sólo excluye `badge`, la celda se edita en línea con selector en vez de texto libre. Hoy se puede teclear una categoría inválida.
- A comprobar: que el filtro de la columna (`filterable: true` en `category`) se comporte bien con `select`. Si cambia la pantalla, toca `test:e2e`.

## 3. Fallo 2b (`typeName` de instalaciones y delimitaciones): sólo petición al backend

**Recomendación:** dejarlo en B-24, que ya existe, sin traducción provisional en el front.

- Seguro: B-24 está en `front/react/docs/PETICIONES-BACKEND.md:38` y ya propone las dos salidas (`Accept-Language` o clave estable). El cliente ya envía la cabecera. La demo lo cubre en el MSW (`demo/mocks/catalog-i18n.ts`).
- Seguro: los tipos de instalación son identidades conocidas en Go (`contexts/facilities/domain/wellknown.go`). No he comprobado si el catálogo se puede ampliar por API.
- Opinión: son catálogos de clasificación, datos de referencia. «Economic Bloc (ASEAN)» lo deja claro en delimitaciones. Un diccionario por identificador en el front duplica la semilla de Go y se desincroniza en silencio.
- Qué hacer: añadir a B-24 la evidencia del humo del 2026-11-28 (Room, Building, Floor; Municipality, Economic Bloc (ASEAN)) y que el informe final lo eleve al orquestador. El backend es este mismo repositorio, pero el encargo no deja tocarlo.

## 4. Fallo 2c (puestos): sí, alinear la demo con el catálogo real de Go

**Recomendación:** cambiar `demo/data/dataset.mjs:727-732` y `demo/config/entities/position.config.json` a los seis estados de Go, con `badgeMap` y filtro sobre `status` (el identificador) y claves nuevas en es, en y ar.

Lo que sé con seguridad:
- Los estados de Go son constantes del dominio: `contexts/hr/domain/catalogs.go:55-60`, identificadores `20000000-0000-0000-0001-00000000000{1..6}`.
- El DTO devuelve `status` (identificador) y `statusName` (`contexts/hr/application/positions.go:108,151`).
- El filtro de la demo usa `10000000-0000-0000-0011-…` (`position.config.json:73-76`), que no existe en Go: por eso no devuelve nada.
- `wellKnown(11, n)` no genera los identificadores de Go: en el conjunto de datos hay que escribirlos literales.
- También cambian `demo/mocks/catalog-i18n.ts:69-72` y `e2e/ingles.e2e.ts:303`, que nombran Cubierto, Abierto, Planificado y Cerrado.

Mi opinión:
- No contradice el punto 3. El estado de un puesto es una enumeración de ciclo de vida con comportamiento en el dominio (`OpenPosition`, `PUT /api/hr/positions/{id}/status`), no un catálogo de clasificación. Mapear seis identificadores fijos es lo mismo que hace `kind` de Productos.
- La clave debe ser el identificador y no `statusName`, que es texto de la semilla en el idioma de la base.
- Riesgo que queda: un identificador fuera del mapa se vería como UUID. Conviene una prueba en `scripts/demo-config.test.mjs` que fije que los seis identificadores de la configuración son los del conjunto de datos, y comprobar qué pinta `BadgeViewer` con un valor sin opción.
- Tonos sugeridos: Active verde, Inactive gris, Vacant aviso, Frozen azul, PendingApproval aviso, Budgeted azul.
- «Vacant» como estado y la columna booleana `vacant` son cosas distintas. La demo debe mantenerlas coherentes: un puesto en estado Vacant no tiene titular.

## 5. Fallo 3 (`displayField` que es una clave ajena): un único punto de resolución

**Recomendación:** escribir una sola función que dé la etiqueta de un registro y aplicarla en tres sitios obligatorios. Los otros dos, sólo si salen gratis.

Diseño: si `config.displayField` coincide con un campo que tiene `lookup` (se busca en el detalle y, si no, en la columna), la etiqueta se resuelve con la caché de lookups (`src/fields/lookup-cache.ts`, `useLookupLabel` en `src/fields/hooks.ts:61`). Mientras carga no se enseña el UUID; el identificador queda como reserva si la referencia no existe.

Obligatorios:
- `src/detail/Sheet.tsx:470`: es el fallo observado.
- `labelOf` en `src/api/hooks.ts:113-116`: sin esto, cualquier lookup que apunte a `supplier` seguirá dando UUID. Hoy no he encontrado ninguno (`lookupEntity: "supplier"` no aparece en `front/angular/config` ni en `demo/config`), pero es el mismo defecto. Como es asíncrona, encadena una segunda resolución: limitarla a un nivel para evitar ciclos.
- `src/grid/GridView.tsx:373` (`rowLabel`): opinión firme, por accesibilidad. Una fila anunciada como UUID incumple en la práctica WCAG 2.4.6 y 4.1.2. La etiqueta ya está en la caché porque la columna la resuelve: basta una lectura síncrona.

Sólo con la misma función, sin pruebas propias:
- `src/shell/CommandPalette.tsx:214`: es una pista secundaria.
- `src/detail/SheetRelations.tsx:81/145`: sólo afecta a entidades con vista de árbol, y Proveedores no la tiene.

Opinión sobre el fondo: lo correcto a largo plazo es que Go devuelva `supplierName` en el DTO, como ya hace con `statusName` y `typeTitle` en puestos. Con eso el título se podría además ordenar y buscar. Anotarlo como petición enlazada con B-7 (etiquetas de referencias).

## 6. Fallo 4 (`withholdingRate`): `decimal` con dos decimales, en el overlay en línea del manifiesto

**Recomendación:** `"type": "decimal", "format": "0.00"` en las tres superficies (columna, `form` y `detail`) del `overlay` de `supplier` en `demo/config/manifest.json`.

Lo que sé con seguridad:
- `percentage` no multiplica por 100, sólo añade «%» (`src/fields/codecs.ts:162`). Técnicamente valen los dos.
- `decimal` viaja como cadena canónica (`codecs.ts:3`), igual que el `"15.00"` que manda Go. `number` enviaría un `Number`: no usarlo.
- `fractionDigitsOf` (`codecs.ts:106-114`) entiende `0.00`, `n2` y `decimals:2`.
- El manifiesto ya cambia `type` por overlay en línea (los lookups de `supplier`, `manifest.json:293-316`), así que es el sitio habitual. `front/angular/config` no se toca.

Mi opinión:
- Con `percentage`, la ficha diría «Retención (%): 15,00 %», redundante, y en edición el «%» no aporta. La etiqueta ya lleva la unidad.
- La cabecera de la columna dice «Retención» sin «%». Si se quiere, se cambia el texto de `entities.supplier.columns.withholdingRate.header` en los tres idiomas; es opcional.

Aparte, visto al pasar y no comprobado contra Go: la pista del formulario dice «De 0 a 50» y el MSW valida de 0 a 100 (`demo/mocks/entities.ts:775`). Si Go limita a 50, la demo debería hacer lo mismo; basta con anotarlo.

## orquestador (por planificador)

El juez ha suspendido 2 veces esta entrega del planificador. Da directrices concretas para que apruebe a la siguiente.

Entrega:
# Plan: front-humo-config (vuelta 2, con los hallazgos del juez)

Base: worktree `C:/Git/Paranoia/Karpo.Fw.Go/.claude/worktrees/humo-front`, rama `fix/front-react-humo`, sobre `origin/main` 0ab9cf2. Las rutas son relativas a `front/react/` salvo que se diga otra cosa. Sólo se toca `front/react/` y `docs/trabajo/front-humo-config/`. Al final se hace un único commit en la rama, sin push.

## 0. Qué cambia respecto a la vuelta anterior

| Hallazgo del juez | Cómo queda resuelto |
|---|---|
| **BLOQUEA**: `labelOf` asíncrono en `createLabelBatcher` (`src/api/hooks.ts`) | Se toma la salida más barata: **sale del alcance**. No se toca `src/api/hooks.ts` ni `src/api/label-batcher.test.ts`, y el rango de `hooks.ts` sale de StrykerJS. Ninguna pantalla lo usa (el `useLookupLabel` de `src/api` sólo está exportado en `src/api/index.ts:59`) y ninguna configuración tiene `lookupEntity: "supplier"`, así que ningún fallo observado depende de él. Se anota en B-7 (§5.6). Con esto ya es cierto que no cambia ninguna API pública del paquete (§2) y que no se añaden llamadas fuera de la caché |
| MSW: dos decimales (§5.5) | `isDecimal` (`demo/mocks/maintenance-core.ts:404`) admite cualquier número de decimales. La validación de la retención usa su propia expresión, `/^\d+(\.\d{1,2})?$/`, y hay un caso negativo `'15.555'` → 422 |
| `getIn` (§5.2) | Decidido: se mueve a `src/fields/record-label.ts`, y `src/detail/form-model.ts` la reexporta. No hay ciclo, porque `form-model.ts` ya importa de `../fields` (`:6-7`) y `src/fields` no importa de `src/detail` salvo en una prueba. `ConflictDialog.tsx`, `SheetField.tsx`, `SheetRelations.tsx` y `form-model.test.ts` no cambian su importación |
| Mutantes vivos de código anterior (§7 T5) | `03-construccion.md` lleva un apartado «Para BACKLOG.md» con fichero, línea, tipo de mutante y herramienta de cada uno. El orquestador lo lleva a `BACKLOG.md`, porque la tarea no puede tocar la raíz |

Comprobado al rehacer el plan:

- `getIn` es puro y sin dependencias (`form-model.ts:16-23`).
- `amount()` (`demo/mocks/entities.ts:397`) devuelve siempre una cadena recortada, así que la expresión de dos decimales se aplica sobre una cadena.
- `src/fields/index.ts:19-20` sólo exporta por nombre `useFieldErrorMessage`, `useFieldText` y `FieldText` desde `./hooks`. Añadir `useRecordLabel` a `src/fields/hooks.ts` no cambia la API pública.

Lo comprobado en la vuelta anterior sigue en pie:

- `filterable` de las columnas se ignora (`src/config/compat.ts:151`): los filtros salen sólo de `filters[]`.
- `normalize.ts` sólo lee `min` y `max` del campo (`:509-510`).
- Go crea los puestos `Active` salvo que el alta diga otro `status` (`contexts/hr/application/positions.go:19,245`). Sólo admite `Active`, `Budgeted` y `Pending Approval` (`contexts/hr/domain/position.go:95`). «Vacant» se deduce (`IsVacantAt` exige `Active` y sin titular).
- Las claves `entities.position.status.*` de `demo/config/i18n/{es,en,ar}.json` están escritas a mano: `npm run i18n:demo` no las regenera.
- La tabla de `docs/COMPATIBILIDAD-CONFIG.md` se genera desde `src/config/compat.ts`, y `compat.test.ts:129` comprueba que está al día.
- La rama de los mapas (b2-front-mapas, sin fusionar) añade `@stryker-mutator/core@10.1.1` y `@stryker-mutator/vitest-runner@10.1.1`, `stryker.config.mjs`, `vitest.stryker.config.ts`, y cambios en `demo/data/dataset.mjs`, `.gitignore` y `docs/LICENCIAS.md`.

## 1. Contextos delimitados afectados

| Contexto | Cambio | Dónde |
|---|---|---|
| **Ninguno del backend** (purchases, assets, facilities, reference, hr) | Ninguno. D-1 y D-127: lo común es el contrato HTTP. Lo que falta del backend va como petición | `docs/PETICIONES-BACKEND.md` (B-7, B-24) |
| **Front React: configuración** (capa anticorrupción de la configuración de Angular y Go) | El normalizador hereda `kind` y `options` de los campos cerrados de `form` hacia el detalle y la columna (fallos 1 y 2a). La reserva de `displayField` se fija antes de esa herencia | `src/config/inherit-options.ts` (nuevo), `src/config/normalize.ts` |
| **Front React: campos y presentación** | Una sola función da la etiqueta de un registro y resuelve el `displayField` cuando es un lookup, con la caché de lookups que ya existe (fallo 3). Sólo en pantallas: ficha, fila de la cuadrícula, paleta y relaciones | `src/fields/record-label.ts` (nuevo), `src/fields/hooks.ts`, `src/detail/form-model.ts` (reexporta `getIn`), `src/detail/Sheet.tsx`, `src/grid/GridView.tsx`, `src/shell/CommandPalette.tsx`, `src/detail/SheetRelations.tsx` |
| **Demo y su configuración** | (1) La retención pasa a `decimal` en el manifiesto. (2) El MSW la limita a 0-50 y a dos decimales, como Go. (3) Puestos se alinea con los seis estados de Go. (4) La semilla de Go envía `status` cuando el alta no es `Active` | `demo/config/manifest.json`, `demo/mocks/entities.ts`, `demo/config/entities/position.config.json`, `demo/data/dataset.mjs` (+ `.d.mts` si cambia el tipo), `demo/mocks/catalog-i18n.ts`, `demo/config/i18n/{es,en,ar}.json`, `scripts/seed-karpo.mjs` |

**Fuera de alcance, a propósito:** `src/api/hooks.ts` (`createLabelBatcher`, `labelOf`, `useLookupLabel` de `src/api`). Ver §0 y D2.

## 2. Artefactos y patrones de obligado cumplimiento

**Contratos DDD del framework (`pkg/domain`, `pkg/application`).** No aplican: la tarea no toca Go. No hay agregados, eventos, comandos, permisos, migraciones ni rutas HTTP nuevas. Sus equivalentes en el front se respetan así:

| Contrato del framework | Equivalente en el front | Cómo se respeta |
|---|---|---|
| Vocabulario: valor frente a etiqueta | `FieldDef.kind` + `options: OptionDef[]` (`src/contracts/config.ts`) | Se reutiliza tal cual. No se cambia `src/contracts`, que es el contrato de la tarea 0 |
| CQRS: lecturas | `resolveLookupLabel` y `cachedLookupLabel` sobre `src/fields/lookup-cache.ts` | Las etiquetas se resuelven **sólo** con esa caché, mediante `useLookupLabel` de `src/fields/hooks.ts`. No se añaden llamadas directas a `api.get` ni rutas nuevas |
| Escrituras, idempotencia, transacción | Sin cambios. Al editar se sigue enviando la clave (`fixed-asset`), no la etiqueta | `codecs.ts:345-360`: `select` guarda `option.value` |
| Permisos | Sin cambios (`permissions` del manifiesto) | — |
| Capa anticorrupción (Evans, cap. 14) | `normalizeEntityConfig` | Toda la herencia se hace allí, no pantalla por pantalla |
| API pública del paquete (la que consume Theros) | `src/*/index.ts` | **No cambia.** `record-label.ts` y `useRecordLabel` no se exportan, y `src/api` no se toca. No hace falta avisar a «Orquestador Theros» |

**Desviaciones:** ninguna. Una nota: React hereda de `form` y Karpo C# no lo hace en el detalle (`detail-field-config.service.ts:58-90`). Es la misma extensión propia que M-8, ya aceptada y documentada en `docs/COMPATIBILIDAD-CONFIG.md` («Herencia de pistas»).

**Patrones obligatorios en esta tarea:**

- *Datos de referencia* (AG Grid, `refData`): se guarda la clave y se muestra la etiqueta. Corresponde a `select` + `options`.
- *Enumeración con una sola fuente* (JSON Schema `oneOf`/`const`/`title`): las opciones salen sólo de `form` y se copian con `structuredClone`.
- `Intl.NumberFormat` (ECMA-402): basta con `kind: decimal` y `format: "0.00"`, porque `formatDecimalString` ya lo usa.
- WCAG 2.2: 2.4.6 y 4.1.2 (el título y el nombre accesible de la fila no son un UUID) y 3.1.2 (los valores van en el idioma de la interfaz).

## 3. Librerías de terceros

| Necesidad | Candidatas | Coste | Complejidad | Funcionalidad | Licencia | Elegida |
|---|---|---|---|---|---|---|
| Resolver la etiqueta del `displayField` | (a) la caché propia `lookup-cache.ts` + `useLookupLabel` de `src/fields`; (b) una consulta nueva de TanStack Query (ya es dependencia) | (a) 0; (b) 0, pero con código duplicado | (a) baja: se reutiliza; (b) dos cachés para lo mismo | Iguales | (b) MIT | **(a)** |
| Formato decimal local | (a) el códec `decimal` existente (Intl); (b) una librería de formato (numeral.js…) | (a) 0; (b) peso en el presupuesto | (a) ninguna | (a) basta | (b) MIT | **(a)** |
| Pruebas de mutación del front | (a) StrykerJS `@stryker-mutator/core` + `vitest-runner` 10.1.1; (b) no medir | (a) sólo dependencia de desarrollo, no entra en el paquete | (a) un fichero de configuración | (a) la exige el juez (§5) | Apache-2.0 | **(a)**, con las mismas versiones exactas que la rama de los mapas |

No hay dependencias nuevas de ejecución ni cambia ningún `go.mod`. StrykerJS ya está aprobado en §8 de `docs/FORMA-DE-TRABAJO.md`.

## 4. Consecuencias de cada decisión (tres niveles)

**D1. Herencia de `kind` y `options` desde `form`, con regla estrecha** (fallos 1 y 2a)

1. **Contextos y pantallas.**
   - Proveedores, `category`: el detalle editable pasa a selector y la columna muestra la etiqueta («Inmovilizado (21x)»).
   - Activos, `class`: el detalle (de sólo lectura) y la columna muestran la etiqueta.
   - Ninguna otra entidad cambia. Lo confirma el barrido del análisis, y una prueba lo fija.
2. **Artefactos.**
   - La celda de `category` en la cuadrícula se edita en línea con selector, porque `column.editable` sale del campo de `form` y `:1362` sólo excluye `badge`. Ya no se puede teclear una categoría inválida.
   - El pegado en la celda pasa por `select.parse`, por valor o por etiqueta.
   - El organigrama no cambia: `fieldDefFor` lee la columna, y ni Proveedores ni Activos tienen vista de árbol.
   - Aparecen avisos `info` nuevos en el informe del manifiesto. Hay que revisar las pruebas que cuentan avisos (`manifest.test.ts`, `icons.contract.test.ts`, `normalize.test.ts`).
3. **Librerías y riesgos.**
   - Sin librerías.
   - Riesgo 1: la reserva de `displayField` (`columns.find(kind==='text')`) cambiaría en una entidad sin `displayField` explícito. Se evita guardando la reserva antes de heredar.
   - Riesgo 2: si Go añade una categoría nueva, se verá cruda y no pasará la validación al editar. Hoy las listas coinciden con Go (`invoice.go:33-42`, `asset.go:40-…`).
   - Riesgo 3: en árabe faltan las claves `options.*` de proveedor y activo. Caen al inglés (reserva `ar → en`), como las demás entidades que no están en `ARABIC_ENTITIES`.

**D2. Etiqueta de registro única, que resuelve el lookup del `displayField` sólo en las pantallas** (fallo 3)

1. **Contextos y pantallas.**
   - Proveedores: el título de la ficha, el nombre accesible de cada fila, la pista de la paleta y las relaciones muestran el nombre del party.
   - Las demás entidades no cambian, porque su `displayField` no es un lookup.
2. **Artefactos.**
   - Mientras la etiqueta carga, el título muestra el nombre de la entidad («Proveedor»), nunca el UUID.
   - Si la carga falla (`resolveLookupLabel` convierte el error en `undefined`), se muestra `row.id`, como hoy, porque no hay otra cosa honrada que enseñar.
   - `rowLabel` es síncrono y lee la caché, que la columna lookup `supplier` ya llena con la misma `LookupDef` (party/id/name). No lanza peticiones.
   - **`createLabelBatcher` y `labelOf` (`src/api/hooks.ts:113-116`) no cambian.** Si un día otra entidad tuviera un lookup a `supplier`, su etiqueta sería el UUID. Hoy no pasa (barrido del manifiesto), y queda anotado en B-7 junto a la petición de `supplierName`.
3. **Librerías y riesgos.**
   - Sin librerías.
   - Para resolver la etiqueta, la ficha hace a lo sumo un GET más por registro abierto, a través del agrupador de la caché. Si la cuadrícula ya la tenía, no hace ninguno.
   - Riesgo aceptado y anotado: si la caché aún no tiene la etiqueta, el nombre accesible de la fila queda en `row.name` o vacío hasta el siguiente pintado.
   - La salida de fondo es `supplierName` en el DTO (B-7). Con ella, también `labelOf` quedaría resuelto sin tocar `src/api`.

**D3. `withholdingRate` como `decimal`, con `format: "0.00"`, `min: 0` y `max: 50`, mediante el overlay del manifiesto** (fallo 4)

1. **Contextos y pantallas.** Proveedores muestra «15,00» en es y «15.00» en en. El formulario y el detalle validan de 0 a 50 antes de enviar, como Go (`supplier.go:68-69`).
2. **Artefactos.**
   - El valor sigue viajando como cadena decimal canónica (`codecs.ts:3`), así que no cambia el contrato.
   - El MSW (`demo/mocks/entities.ts:775`) pasa a exigir de 0 a 50 **y como mucho dos decimales**, con el mensaje «from 0 to 50, with two decimals». Ahora la demo rechaza lo mismo que el backend (`cents` en Go).
   - El códec del front no limita los decimales al escribir: `format: "0.00"` sólo afecta a cómo se pinta. Un valor como `15.555` lo rechaza el servidor con 422, igual que Go, y el formulario muestra el error del campo como con cualquier 422. Se acepta: es el mismo camino que hoy siguen el resto de importes.
3. **Librerías y riesgos.**
   - Sin librerías.
   - Riesgo: alguna prueba de la demo que use una retención mayor de 50 o con más de dos decimales. El conjunto de datos sólo usa 0, 7 y 15 (`dataset.mjs:548`).

**D4. Puestos con los seis estados de Go; la insignia y el filtro van sobre `status` (el identificador)** (fallo 2c)

1. **Contextos y pantallas.**
   - Con Go real, la insignia muestra «Activo» y el filtro funciona; hoy no devuelve nada.
   - En la demo, los puestos pasan a `Active`, salvo tres que se crean `Budgeted` o `Pending Approval` para que se vean al menos dos estados.
   - Las vacantes bajan de 7 a 4, porque en Go sólo es vacante un puesto activo sin titular.
2. **Artefactos.** Cambian juntos:
   - `position.config.json`: la columna, el detalle, el filtro y el `badgeField` del árbol;
   - `dataset.mjs`;
   - `catalog-i18n.ts`;
   - `seed-karpo.mjs`, que envía `status` en el alta de esos tres puestos;
   - los diccionarios es, en y ar;
   - `scripts/demo-handlers.test.mjs:547-549`;
   - `e2e/ingles.e2e.ts:300-303`;
   - y, si cuentan vacantes, `scripts/demo-dataset.test.mjs` y `e2e/organigrama.e2e.ts`.
3. **Librerías y riesgos.**
   - Sin librerías.
   - Riesgo de conflicto con la rama de los mapas en `dataset.mjs`: sólo se toca el bloque de puestos (`:715-760`).
   - Los identificadores quedan fijados contra `contexts/hr/domain/wellknown.go` con una prueba de contrato. Si Go los cambia, la prueba falla.

**D5. `typeName` de Instalaciones y Delimitaciones, y los nombres de países y festivos** (fallo 2b y observaciones)

1. Con Go real se siguen viendo en inglés. En la demo los traduce el MSW.
2. Sólo cambia `docs/PETICIONES-BACKEND.md`: B-24 recibe la evidencia del humo del 2026-11-28 con Go real (Room, Building, Floor; Municipality; Economic Bloc (ASEAN); países y festivos de la semilla).
3. Sin código ni riesgo. No se mete un diccionario de nombres en el front (W3C: separar identificador y texto visible).

**D6. Nombres de sala «truncados»** (`dataset.mjs:335`)

1. Es cosmético y lo genera el propio conjunto de datos.
2. Corregirlo cambia los nombres de toda la demo: `demo-dataset.test.mjs`, las pruebas e2e que buscan instalaciones por nombre y las capturas versionadas.
3. Por eso **se anota y no se corrige**, en `docs/trabajo/front-humo-config/03-construccion.md`, apartado «Para BACKLOG.md».

## 5. Diseño detallado

### 5.1 `src/config/inherit-options.ts` (nuevo, puro, sin React)

```ts
import type { ColumnDef, FieldDef, SectionDef } from '../contracts';

export interface InheritedOptions {
  scope: 'detail' | 'column';
  field: string;
  /** índices normalizados: [i, j] en el detalle, [k] en las columnas */
  at: number[];
  from: 'form' | 'detail';
  kind: 'select' | 'multiselect';
}

/** ¿Es una fuente válida? kind select|multiselect, options no vacías, sin lookup. */
export function isClosedChoice(def: FieldDef): boolean;

/** ¿Puede heredar? kind === 'text', sin options (o vacías), sin lookup. */
export function canInheritChoice(def: FieldDef): boolean;

/**
 * Muta in situ el detalle y las columnas. Copia `kind` y `options` (con structuredClone) del homónimo
 * cerrado. Detalle: la fuente es `form`. Columna: la fuente es `form` y, si no hay, el detalle ya
 * heredado. Si un `field` se repite, gana el primero (como M-8). No toca `editable`, `label` ni
 * nada más. Devuelve lo heredado, para que normalize emita los avisos.
 */
export function inheritChoices(
  detail: SectionDef[],
  columns: ColumnDef[],
  form: SectionDef[] | undefined,
): InheritedOptions[];
```

- La columna toma el `kind` de la fuente (`select` o `multiselect`), nunca `badge`.
- Si las `options` de la fuente traen `tone` o `icon`, se copian tal cual.
- Para escribir sin `as unknown as Record` se usan los tipos ampliados de `normalize.ts` (`FieldDefExt`, `SectionDefExt`), exportándolos si la firma los necesita. No se cambia `src/contracts`.

**Cambios en `normalize.ts`** (bloque `:1340-1374`):

1. Justo después de `inheritFromForm(...)`, y antes de construir `formFields` y `detailFields` para `column.editable`:
   ```ts
   const textFallback = columns.find((c) => c.kind === 'text')?.field; // antes de heredar
   for (const h of inheritChoices(detailSections, columns, form?.sections)) warn(ctx, pathOf(h), msgOf(h), 'info');
   ```
2. Los avisos se escriben así:
   - la ruta es `detail.sections[i].fields[j]` o `grid.columns[k]`;
   - el mensaje es exactamente «el campo \`<field>\` hereda el tipo \`<kind>\` y sus opciones de \`<from>\`».
3. En el cálculo de `displayField`, `columns.find((c) => c.kind === 'text')?.field` se sustituye por `textFallback`.
4. `inheritFromForm` (M-8) no cambia.
5. Si `form` es `null` (entidad sin formulario), el detalle no tiene fuente. Las columnas sólo heredan del detalle si éste trae opciones propias.

### 5.2 `src/fields/record-label.ts` (nuevo, puro) y el gancho

```ts
import type { EntityConfig, FieldDef, Row } from '../contracts';

/** Lee una ruta con punto ('location.country'). Se mueve aquí desde src/detail/form-model.ts, sin cambios. */
export function getIn(source: unknown, path: string): unknown;

/**
 * Definición lookup del displayField: la primera que encuentre, en este orden: columnas, secciones
 * del detalle y secciones del formulario, con field === displayField, kind === 'lookup' y lookup
 * definido. Si no, undefined.
 */
export function displayLookupOf(config: EntityConfig): FieldDef | undefined;

/** Valor crudo del displayField (con getIn). */
export function displayValueOf(row: Row, config: EntityConfig): unknown;

/**
 * Etiqueta síncrona, sin red. Si el displayField no es lookup: String(valor), o undefined si el valor
 * es null, undefined o ''. Si es lookup: cachedLookupLabel(lookup, valor), o undefined si no está en
 * la caché. Nunca devuelve el UUID de un lookup.
 */
export function recordLabel(row: Row, config: EntityConfig): string | undefined;
```

**`getIn`, decidido.** El cuerpo de `getIn` se mueve de `src/detail/form-model.ts:16-23` a `record-label.ts` sin cambios. `form-model.ts` lo sustituye por:

```ts
export { getIn } from '../fields/record-label';
```

Así `ConflictDialog.tsx:8`, `SheetField.tsx:8`, `SheetRelations.tsx:18`, `Sheet.tsx:23`, `form-model.ts:55` y `form-model.test.ts:13` no cambian su importación. No se crea ningún ciclo: `form-model.ts` ya importa de `../fields` (`:6-7`), y `src/fields` sólo importa de `src/detail` en una prueba (`empty-sheet.test.tsx`), no en código. `record-label.ts` importa sólo `../contracts` y `./lookup-cache`.

**En `src/fields/hooks.ts`:**

```ts
/** Etiqueta del registro, resolviendo el lookup del displayField con useLookupLabel (de este mismo fichero). */
export function useRecordLabel(row: Row | undefined, config: EntityConfig): { label: string | undefined; loading: boolean };
```

- Se llama siempre, sin condiciones, por las reglas de los ganchos.
- Llama siempre a `useLookupLabel`. Si no hay lookup, lo hace con una definición constante de módulo (`NO_LOOKUP`) y **sin valor**, y devuelve `{ label: row ? recordLabel(row, config) : undefined, loading: false }` sin mirar el `loading` del gancho: `useLookupLabel` (`fields/hooks.ts:61-75`) deja `loading` en `true` para siempre cuando no hay lookup.
- Si hay lookup, devuelve `{ label: resuelta ?? undefined, loading }` del gancho. No llama a `api.get` por su cuenta.
- `useRecordLabel` **no** se añade a `src/fields/index.ts`, que sólo exporta por nombre (`:19-20`). Tampoco `record-label.ts`.

**Llamadas:**

| Sitio | Hoy | Después |
|---|---|---|
| `src/detail/Sheet.tsx:466-470` | `String(getIn(row, displayField) ?? row.id)` | `const { label, loading } = useRecordLabel(row, config)`. En lectura y edición, el título es `label ?? (loading ? resolve(config.name) : String(row.id))`. El alta no cambia |
| `src/grid/GridView.tsx:370-376` (`rowLabel`) | valor crudo | `recordLabel(row, config)`. Si da `undefined` y el `displayField` es un lookup: `row.name` si es cadena y, si no, `''`. Si no es lookup, como hoy (`?? row.name ?? row.id`). Las dependencias del `useCallback` pasan a `[config]` |
| `src/shell/CommandPalette.tsx:214` | valor crudo | `recordLabel(rows[0], config) ?? String(rows[0]?.id ?? '')` |
| `src/detail/SheetRelations.tsx:81,145` | valor crudo | `recordLabel(row, config) ?? String(row.id)` y `recordLabel(query.data, config) ?? parentId` |
| `src/api/hooks.ts:113-116` (`labelOf`) | valor crudo | **Sin cambios** (fuera de alcance, ver D2 y B-7) |
| `src/shell/test-doubles.tsx:38` | — | Sin cambios (es un doble de prueba) |

### 5.3 `demo/config/manifest.json`: overlay de `supplier`

Se añaden, con fusión por `field`:

- en `grid.columns`: `{ "field": "withholdingRate", "type": "decimal", "format": "0.00" }`;
- en `form.sections[id=main].fields` y en `detail.sections[id=main].fields`: `{ "field": "withholdingRate", "type": "decimal", "format": "0.00", "min": 0, "max": 50 }`.

No se usan `validators`: `merge.ts` los identifica por `value` y los fundiría mal.

### 5.4 Puestos (`demo/config/entities/position.config.json` y la demo)

**Los seis estados**, en el orden de `contexts/hr/domain/wellknown.go`:

| Identificador | Nombre en Go | Clave | es | en | ar | Color |
|---|---|---|---|---|---|---|
| `20000000-0000-0000-0001-000000000001` | Active | `entities.position.status.active` | Activo | Active | نشط | green |
| `…-000000000002` | Inactive | `entities.position.status.inactive` | Inactivo | Inactive | غير نشط | gray |
| `…-000000000003` | Vacant | `entities.position.status.vacant` | Vacante | Vacant | شاغر | warning |
| `…-000000000004` | Frozen | `entities.position.status.frozen` | Congelado | Frozen | مجمّد | blue |
| `…-000000000005` | Pending Approval | `entities.position.status.pendingApproval` | Pendiente de aprobación | Pending approval | بانتظار الموافقة | purple |
| `…-000000000006` | Budgeted | `entities.position.status.budgeted` | Presupuestado | Budgeted | مدرج في الميزانية | blue |

**`position.config.json`:**

- La columna `statusName` pasa a `{ "field": "status", "headerKey": "entities.position.columns.status", "type": "badge", "badgeMap": { "<id>": { "label", "labelKey", "color" } × 6 } }`.
- El detalle `statusName` (text) pasa a `{ "field": "status", "type": "select", "editable": false, "options": [6 × { value, label, labelKey }] }`.
- El filtro `status` usa las seis opciones con los identificadores de Go.
- `views[0].badgeField` pasa a `"status"`.
- En es, en y ar, `columns.statusName` se renombra a `columns.status`; se quitan `status.planned|open|filled|closed` y se añaden las seis claves.

**`demo/data/dataset.mjs:715-760`:**

- `positionStatuses` son los seis, con `ID` literal, y `Name` y `Description` en inglés copiados de `wellknown.go`.
- Estado de cada puesto:
  - por omisión, `Active`;
  - los índices 34 y 44 de `VACANT`, `Budgeted`;
  - el 39, `Pending Approval`;
  - esos tres, con `vacant = false` y sin titular.
- Si `dataset.d.mts` describe el tipo, se ajusta.
- La traza del conjunto de datos debe seguir siendo determinista.

**Resto de la demo:**

- `demo/mocks/catalog-i18n.ts:69-76`: las entradas de los cuatro estados en español se sustituyen por los seis nombres de Go (`entry('Active','Activo','Active')`…), con sus descripciones, y se actualiza el comentario.
- `scripts/seed-karpo.mjs:334`: el alta envía `status: p.status` sólo si no es el identificador de `Active`. `fill` sólo se llama cuando hay titular, como hoy.

### 5.5 `demo/mocks/entities.ts:775`

```ts
v.require(/^\d+(\.\d{1,2})?$/.test(rate) && Number(rate) <= 50, 'withholdingRate', 'range', 'from 0 to 50, with two decimals');
```

`rate` ya es una cadena recortada (`amount`, `:397`). La expresión excluye los negativos y más de dos decimales, así que sustituye a `isDecimal(rate) && Number(rate) >= 0` en esta línea. `isDecimal` no cambia, porque la usan otros importes.

### 5.6 Documentación

- **`docs/COMPATIBILIDAD-CONFIG.md`, «Herencia de pistas»:** un párrafo nuevo, «Herencia de opciones», con la regla de 5.1, el aviso y la reserva de `displayField`.
- **`src/config/compat.ts:47`:** la fila `displayField` añade «en la ficha, la fila, la paleta y las relaciones, si es un lookup se muestra su etiqueta resuelta». Después se regenera la tabla del documento con `renderCompatTable` (lo comprueba `compat.test.ts:129`).
- **`docs/PETICIONES-BACKEND.md`:**
  - **B-7:** evidencia del 2026-11-28. Proveedores usa como `displayField` el UUID del party. Se pide `supplierName` en `SupplierDTO`, o `?expand=labels`. Además: la etiqueta que da `createLabelBatcher`/`labelOf` (`src/api/hooks.ts`) a un lookup que apunte a una entidad cuyo `displayField` sea a su vez un lookup sigue siendo el valor crudo. Hoy ninguna configuración apunta a `supplier`. Con `supplierName` se resuelve sin tocar el front, y si no llega, el arreglo del front debe resolver sólo los ids pedidos, dentro de `runPool` y con la caché de lookups, y avisar a Theros porque cambia una API pública.
  - **B-24:** evidencia con Go real (Room, Building, Floor; Municipality; Economic Bloc (ASEAN); países y festivos de la semilla en inglés). Los estados de puesto ya se resuelven en el front con su identificador estable.
- **`docs/trabajo/front-humo-config/03-construccion.md`:** lo hecho, las medidas y la prueba que falló antes de cada arreglo, y un apartado **«Para BACKLOG.md»** que el orquestador lleva a la raíz. Contiene:
  - D6, los nombres de sala;
  - los riesgos aceptados de D1 (valor de Go fuera de la lista; árabe sin claves `options.*`) y de D2 (fila sin etiqueta en caché; `labelOf` sin resolver);
  - los mutantes vivos de código anterior, uno por fila, con fichero, línea, tipo de mutante y herramienta (StrykerJS 10.1.1).

## 6. Reparto en tareas

| # | Tarea | Ficheros (propios) | Depende de | Modelo · esfuerzo | Por qué |
|---|---|---|---|---|---|
| T1 | Herencia de opciones (5.1) y sus pruebas | `src/config/inherit-options.ts` y `.test.ts`, `src/config/normalize.ts`, y los ajustes de recuento de avisos en `src/config/*.test.ts` | — | Sonnet · alto | La lógica es corta y está del todo especificada. El esfuerzo alto cubre el orden respecto a `editable` y `displayField`, que es sutil |
| T2 | Etiqueta de registro (5.2) y sus pruebas | `src/fields/record-label.ts` y `.test.ts`, `src/fields/hooks.ts`, `src/detail/form-model.ts` (sólo la reexportación), `Sheet.tsx`, `GridView.tsx`, `CommandPalette.tsx`, `SheetRelations.tsx` y sus pruebas `.tsx` | — | Sonnet · alto | Sin `labelOf`, ya no hay concurrencia asíncrona: son cuatro sitios síncronos y un gancho. El esfuerzo alto cubre las reglas de los ganchos y el `loading` de `useLookupLabel` |
| T3 | Demo: retención, MSW y Puestos (5.3-5.5) y sus pruebas | `demo/config/manifest.json`, `demo/mocks/entities.ts`, `demo/config/entities/position.config.json`, `demo/data/dataset.mjs`/`.d.mts`, `demo/mocks/catalog-i18n.ts`, `demo/config/i18n/{es,en,ar}.json`, `scripts/seed-karpo.mjs`, `scripts/demo-handlers.test.mjs`, `scripts/demo-dataset.test.mjs`, `src/config/demo-humo.test.ts` (nuevo), `e2e/ingles.e2e.ts` y, si hace falta, `e2e/organigrama.e2e.ts` | — | Sonnet · medio | Cambios mecánicos de datos y configuración, con el contenido exacto ya dado |
| T4 | Documentación (5.6, salvo `03-construccion.md`) | `docs/COMPATIBILIDAD-CONFIG.md`, `src/config/compat.ts` (fila `displayField`), `docs/PETICIONES-BACKEND.md` | T1, T2 | Sonnet · bajo | El texto ya está redactado en el plan; sólo hay que regenerar la tabla |
| T5 | e2e de Proveedores, StrykerJS, batería, cobertura y humo en vivo; memoria de trabajo y commit | `e2e/proveedores.e2e.ts` (nuevo), `package.json`, `package-lock.json`, `.gitignore`, `stryker.front-humo.config.mjs`, `vitest.stryker-humo.config.ts`, `docs/LICENCIAS.md` si `licencias --check` lo pide, `docs/trabajo/front-humo-config/03-construccion.md` | T1-T4 | El constructor (modelo de la sesión) · medio | Integra, mide y decide si algo vuelve a T1-T3. No conviene delegarlo |

**Paralelo:** T1, T2 y T3 a la vez, porque sus ficheros no se solapan. T4 va después de T1 y T2, y T5 al final.

Sólo una cosa toca a dos tareas: los recuentos de avisos que suban por T1 en pruebas que no son de T3. Esos ajustes son de T1.

Es el plan más barato que cumple: dos módulos pequeños y puros, sin cambiar contratos, API pública ni dependencias de ejecución.

## 7. Pruebas

**Regla:** cada prueba nueva **se ejecuta primero sobre el código sin cambiar y debe fallar**. Se anota en `03-construccion.md` que falló, y después pasa. Los nombres de las pruebas siguen la convención del fichero en que van.

### T1: `src/config/inherit-options.test.ts` (unit, node)

**Con la configuración real de la demo** (`loadDemoReport()` de `__fixtures__/demo-config.ts`):

- *(falla hoy)* `supplier`: el campo `category` del detalle es `kind: 'select'`, con 10 opciones cuyos `value` coinciden con los de `form` y cuyos `label.key` son `entities.supplier.options.category.<valor>`.
- *(falla hoy)* `supplier`: la columna `category` es `select`, con las mismas 10 opciones, y `editable === true`.
- *(falla hoy)* `asset`: la columna `class` y el detalle `class` son `select`, con las opciones de `form`. El detalle sigue con `editable === false`.
- En toda la demo, las únicas columnas y campos del detalle que heredan son exactamente `supplier.category` y `asset.class` (columna y detalle de cada uno). Así se fija el barrido.
- Hay un aviso `info` por cada herencia, con el mensaje exacto de 5.1.

**Casos sintéticos con `normalizeEntityConfig`:**

- Negativo: un campo del detalle con `options` propias no se toca.
- Negativo: un `lookup` no se toca.
- Negativo: `checkbox` y `badge` no se tocan.
- Negativo: un `text` sin homónimo cerrado sigue siendo `text`.
- Negativo: un homónimo de `form` que es `lookup` no sirve de fuente.
- La columna hereda del detalle cuando `form` no tiene el campo.
- Copia profunda: mutar las `options` del detalle no cambia las de `form`.
- Si el `field` está repetido en `form`, gana el primero.
- *(falla con la regla si no se captura antes la reserva)* Una entidad **sin `displayField`**, cuya primera columna `text` hereda `select`, conserva como `displayField` esa misma columna.
- `multiselect` se hereda como `multiselect`.

### T2

**`src/fields/record-label.test.ts` (unit):**

- `getIn`: rutas con punto, tramo ausente y tramo no objeto. Son los mismos casos de `form-model.test.ts:39-43`, que sigue pasando por la reexportación.
- `displayLookupOf`: busca primero en las columnas, luego en el detalle y luego en el formulario. Devuelve `undefined` si el campo no es un lookup.
- `recordLabel`:
  - con un campo que no es lookup, devuelve `String`;
  - con un valor vacío, `undefined`;
  - con un lookup en caché, la etiqueta;
  - con un lookup fuera de la caché, `undefined` y **nunca** el UUID.
- Admite rutas con punto.

**`useRecordLabel`** (en la prueba de ganchos de `src/fields`, o en una nueva con `renderHook`):

- Sin lookup: `loading === false` desde el primer pintado y la etiqueta es el valor.
- Con lookup y caché vacía: primero `loading === true` y sin etiqueta; después, la etiqueta del party. Se comprueba que hace **un solo** GET y que pasa por la caché: una segunda llamada con el mismo id no lanza otro.

**Componente `Sheet`** (el `.test.tsx` del detalle que ya existe, o uno nuevo):

- *(falla hoy)* Un proveedor con `supplier` = UUID y un API de prueba que devuelve el party con `name`: el título acaba siendo el nombre.
- Mientras el GET está pendiente, el título es el nombre de la entidad y no contiene el UUID.
- Si el GET falla, el título es `row.id`.
- Regresión: una entidad con `displayField` de texto sigue igual.

**Componente `GridView`:**

- *(falla hoy)* Con la caché llena, el nombre accesible de la fila del proveedor es el nombre del party.
- Sin caché, no es el UUID.

### T3

**`src/config/demo-humo.test.ts` (unit):**

- *(falla hoy)* `supplier.withholdingRate` es `kind: 'decimal'` con `format: '0.00'` en la columna, el formulario y el detalle, y tiene `min` 0 y `max` 50 en el formulario y el detalle.
- `getCodec('decimal').format('15.00', def, 'es') === '15,00'` y `format('0', def, 'es') === '0,00'`.
- *(falla hoy)* Puestos: la columna `status` es `badge` con 6 opciones. Sus `value` son exactamente los identificadores que se extraen con una expresión regular de `../../contexts/hr/domain/wellknown.go` (`WellKnownPositionStatuses`), en ese orden.
- El filtro `status` tiene las mismas opciones.
- `views[0].badgeField === 'status'`.
- Las seis claves existen en es, en y ar.

**`scripts/demo-handlers.test.mjs`:**

- *(falla hoy)* `PUT` y `POST` de un proveedor con `withholdingRate: '60'` dan 422 `range`.
- *(falla hoy)* Con `withholdingRate: '15.555'` dan 422 `range`.
- Con `'50'` y con `'7.5'` dan 2xx.
- Los catálogos `position-statuses` devuelven en `es` `['Activo','Inactivo','Vacante','Congelado','Pendiente de aprobación','Presupuestado']`, y en `en` los nombres de Go. Esto sustituye la aserción de `:549`.

**`scripts/demo-dataset.test.mjs`:**

- Todo puesto con titular es `Active` y tiene `vacant === false`.
- Hay exactamente dos puestos `Budgeted` y uno `Pending Approval`, sin titular y con `vacant === false`.

**`e2e/ingles.e2e.ts:300-303`:**

- El conjunto permitido pasa a ser {Active, Inactive, Vacant, Frozen, Pending approval, Budgeted}.
- Las palabras prohibidas pasan a ser {Activo, Inactivo, Vacante, Congelado, Pendiente de aprobación, Presupuestado}.
- Se mantiene que haya «al menos dos estados distintos».

### T5

**`e2e/proveedores.e2e.ts`** (modo demo, con `e2eSuite` como los demás):

- En `/supplier`, ninguna celda de «Categoría» muestra un valor crudo de la lista (`fixed-asset`, `transport`…), y al menos una muestra su etiqueta en español.
- Ninguna celda de «Retención» casa con `/^\d+\.\d{2}$/`, y alguna casa con `/^\d+,\d{2}$/`.
- La ficha de un proveedor en `?mode=edit` tiene un título que no casa con un UUID (`/^[0-9a-f-]{36}$/i`) y un `combobox` (o el rol del selector de la aplicación) llamado «Categoría de gasto».
- En `/asset`, la «Clase» se ve en español.

**Batería y medidas** (en `front/react`):

1. `npm run check`, en verde.
2. `npm run test:e2e`, en verde: cambian pantallas, y `ingles.e2e.ts` y `organigrama.e2e.ts` dependen de Puestos.
3. `npm run coverage`: al menos 80 % de líneas en `src/config/**` y `src/fields/**` (umbrales de `vitest.config.ts`), y los ficheros nuevos también al 80 % o más.
4. **Mutación (StrykerJS, §8):**
   - **Instalación.** Si `origin/main` ya trae StrykerJS (`git fetch origin && git show origin/main:front/react/package.json | grep stryker`), se usa el que hay. Si no:
     - `npm install -D -E @stryker-mutator/core@10.1.1 @stryker-mutator/vitest-runner@10.1.1`, las mismas versiones que la rama de los mapas, para que el conflicto en `package.json` sea trivial;
     - en `.gitignore`, `reports/` y `.stryker-tmp/`;
     - `npm run licencias -- --check`; si se queja, `npm run licencias` y se versiona `docs/LICENCIAS.md`.
   - **Configuración propia, con otro nombre**, para no chocar (adición contra adición) con el `stryker.config.mjs` de la rama de los mapas:
     - `stryker.front-humo.config.mjs`: `testRunner: 'vitest'`, `vitest.configFile: 'vitest.stryker-humo.config.ts'`, `coverageAnalysis: 'perTest'`, `reporters: ['clear-text','progress','html']`, `htmlReporter.fileName: 'reports/mutation/front-humo.html'`, `tempDirName: '.stryker-tmp'`, `concurrency: 4`, `timeoutFactor: 3`.
     - `mutate`: `src/config/inherit-options.ts` y `src/fields/record-label.ts`. Ya no hay rango de `src/api/hooks.ts`, que no se toca.
     - `vitest.stryker-humo.config.ts`: un proyecto `unit` en `node` que incluye `src/config/inherit-options.test.ts`, `src/config/demo-humo.test.ts` y `src/fields/record-label.test.ts`.
   - **Ejecución:** `npx stryker run stryker.front-humo.config.mjs`.
   - **Criterio:**
     - en el código nuevo no queda ningún superviviente ni ningún «NO COVERED»;
     - si sobrevive un mutante en código anterior a la tarea del que el cambio no depende, va al apartado «Para BACKLOG.md» de `03-construccion.md` con su fichero, línea, tipo de mutante y herramienta;
     - si StrykerJS no arranca, se anota «no ejecutada», nunca «aprobada».
5. **Humo en vivo** contra la instancia que ya corre en http://127.0.0.1:5173 (modo go; Vite recarga los cambios de esta misma carpeta):
   - **no** se para ni se relanza;
   - **no** se ejecuta `e2e/local.e2e.ts`, porque lanza su propio `karpo:local` y chocaría con la instancia;
   - se entra como `admin`, con la contraseña de `.karpo-local/credenciales.json`, que no se copia en ningún documento;
   - en Proveedores (cuadrícula y `/supplier/<id>?mode=edit`), Activos y Puestos se comprueba que la categoría sale en español, el selector, el título con el nombre y la retención «15,00»;
   - se guarda un cambio de categoría (la base es un SQLite temporal y desechable);
   - Puestos sólo mostrará «Activo» porque la base de esta instancia se sembró con el `seed-karpo.mjs` antiguo: es lo esperado. Los estados `Budgeted` y `Pending Approval` se ven en la demo y en la próxima siembra;
   - Instalaciones y Delimitaciones seguirán en inglés: es lo esperado, B-24;
   - las capturas se dejan en el directorio temporal de la sesión, no en el repositorio.
6. Por último, `git status` sólo muestra rutas de `front/react/` y `docs/trabajo/front-humo-config/`. Después va el commit único, `fix(front): …`, en español y con la línea de atribución, sin push.

## 8. Decisiones para Javier

Ninguna. Todas las de esta tarea son técnicas y reversibles, y quedan anotadas en la memoria de trabajo:

- la herencia de opciones;
- la etiqueta de registro, sólo en las pantallas;
- dejar `labelOf` como está y anotarlo en B-7;
- la retención como `decimal`, con el MSW alineado con Go;
- los estados de Puestos en la demo;
- no corregir los nombres de sala;
- StrykerJS como dependencia de desarrollo, ya aprobado en §8.

## 9. Consultas al asesor

Ninguna.

Hallazgos:
- [juez-plan] BLOQUEA (mutación del código nuevo, §5 juez de construcción y criterio del propio plan en §7 T5.4): el plan exige «en el código nuevo no queda ningún superviviente ni ningún NO COVERED», pero `mutate` sólo incluye `src/config/inherit-options.ts` y `src/fields/record-label.ts`. Queda fuera código nuevo con lógica de decisión: (a) `useRecordLabel` en `src/fields/hooks.ts` (la rama NO_LOOKUP, el uso o no del `loading` del gancho y el `label ?? undefined`), que es justo donde vive el comportamiento de D2; (b) las líneas nuevas de `src/config/normalize.ts` (captura de `textFallback` antes de heredar, la llamada a `inheritChoices` y la emisión de avisos). Además `vitest.stryker-humo.config.ts` sólo define un proyecto `node`, y la prueba de `useRecordLabel` con `renderHook` necesita jsdom. Para aprobar, elegir una de dos y escribirla en §5.2 y §7 T5.4: (1) sacar la decisión a una función pura en `record-label.ts` (por ejemplo `titleOf(row, config, lookup: {label, loading} | undefined): string | undefined` que encierre también la regla del título de `Sheet.tsx`: `label ?? (loading ? nombre : row.id)`), dejar `useRecordLabel` como envoltorio sin ramas y probar la función en el proyecto node; o (2) añadir a `mutate` los rangos `src/fields/hooks.ts:<inicio>-<fin>` de `useRecordLabel` y `src/config/normalize.ts:<inicio>-<fin>` de las líneas cambiadas (StrykerJS admite rangos `fichero:línea-línea`), y un proyecto jsdom en `vitest.stryker-humo.config.ts` con la prueba del gancho y las de `normalize` que ejerciten esas líneas. La opción (1) es la más barata.
- [juez-plan] Menor (corregir el texto, no cambia el diseño): §5.2 dice que `useLookupLabel` (`src/fields/hooks.ts:61-86`) deja `loading` en `true` para siempre cuando no hay lookup. Sólo es así si además hay valor: `loading = Boolean(api && id && label === undefined && !resolved)`, y sin valor `id` es `undefined` y `loading` es `false`. El diseño (llamarlo sin valor e ignorar su `loading`) sigue siendo correcto; conviene dejar la razón exacta para que el constructor no la pruebe mal.
- [juez-plan] Menor: §5.1 dice que `FieldDefExt` y `SectionDefExt` son tipos de `normalize.ts` y que habría que exportarlos; están ya exportados desde `src/config/types.ts` (`normalize.ts:26-33` los importa de allí). Importarlos de `./types`.
- [juez-plan] Menor: §7 T3 lee `../../contexts/hr/domain/wellknown.go` sin decir respecto a qué. Fijar la ruta con `fileURLToPath(new URL('../../../../contexts/hr/domain/wellknown.go', import.meta.url))` (desde `src/config/`) o `path.resolve(process.cwd(), '../../contexts/...')`, y que la prueba falle con un mensaje claro si el fichero no existe. Anotar en «Para BACKLOG.md» que esta prueba depende del árbol de Go y habrá que revisarla en la separación framework/ERP (`docs/plan/SEPARACION-FW-ERP.md`).

## Recomendación del asesor (planificador, front-humo-config, vuelta 3)

**Resumen.** El plan sólo suspende por una incoherencia: promete «ningún superviviente ni NO COVERED en el código nuevo», pero deja código nuevo con decisiones fuera de `mutate`. El diseño (D1 a D6) no cambia. Hay que sacar todas las decisiones nuevas a funciones puras, mutar por rango las pocas líneas nuevas que queden fuera, y declarar por escrito qué no se muta y por qué.

Lo comprobado en el worktree `humo-front` va marcado «(comprobado)»; el resto es mi opinión.

### 1. Bloqueo: el alcance de la mutación debe coincidir con el código nuevo

Aplicar la opción (1) del juez, ampliada, y un trozo pequeño de la (2).

**a) Decisiones de D2 a funciones puras en `src/fields/record-label.ts`.** Ahí ya se mutan, en el proyecto node. Escribir sus firmas en §5.2:

- `titleOf(row, entityName, state: { label: string | undefined; loading: boolean }): string` encierra la regla del título de `Sheet.tsx`: `label ?? (loading ? entityName : String(row.id))`.
- `rowLabelOf(row, config): string` encierra la regla de `GridView.rowLabel`, incluida la rama «`displayField` es lookup y no está en caché → `row.name` si es cadena, si no `''`».
- `recordLabelOr(row, config, fallback: string): string` sirve a `CommandPalette` y a los dos sitios de `SheetRelations`.
- `lookupArgsOf(row, config): { def: FieldDef; value: unknown }` devuelve la definición lookup y el valor, o `NO_LOOKUP` y `undefined` si no hay lookup. `NO_LOOKUP` pasa a `record-label.ts`.

Con esto `useRecordLabel` queda sin ramas:

```ts
const { def, value } = lookupArgsOf(row, config);
const state = useLookupLabel(def, value);
return recordLabelState(row, config, state); // pura, en record-label.ts
```

Los cuatro sitios de llamada (`Sheet`, `GridView`, `CommandPalette`, `SheetRelations`) quedan en una llamada sin `??` ni ternarios. Cada función pura lleva su tabla de casos en `record-label.test.ts`, en §7 T2.

**b) Avisos de D1 a `inherit-options.ts`.** `inheritChoices` devuelve cada herencia ya con `path` y `message`. Así el formato del aviso se muta en el módulo nuevo y no en `normalize.ts`.

**c) `normalize.ts` por rango.** Sus líneas nuevas son la captura de `textFallback`, el bucle con `warn(…, 'info')` y el uso de `textFallback` en `displayField`. No se pueden sacar del todo, porque lo que importa es el orden. Añadir a `mutate` el rango `src/config/normalize.ts:<inicio>-<fin>`; StrykerJS admite `fichero:línea-línea`.

- El constructor fija los números de línea después de escribir el código y los anota en `03-construccion.md`.
- Basta el proyecto node, porque `inherit-options.test.ts` ya usa `normalizeEntityConfig` y `loadDemoReport()`.
- Las pruebas que matan esos mutantes ya están en §7 T1: el aviso `info` con ruta y mensaje exactos, y la entidad sin `displayField` cuya primera columna `text` hereda `select`.
- Añadir una aserción explícita de `severity === 'info'` y otra del número exacto de avisos de herencia: matan el `StringLiteral` y el `BlockStatement` del bucle.

**d) `useRecordLabel` por rango, con proyecto jsdom.** Aunque no tenga ramas, es código nuevo. Añadir `src/fields/hooks.ts:<inicio>-<fin>` a `mutate`. En `vitest.stryker-humo.config.ts`, añadir un segundo proyecto `components`:

- `environment: 'jsdom'` y `setupFiles: ['src/test/setup.ts']`, igual que en `vitest.config.ts` (comprobado);
- incluye sólo la prueba del gancho, por ejemplo `src/fields/record-label-hook.test.tsx`. Debe ser `.tsx` para que el `vitest.config.ts` normal la meta en jsdom (comprobado: `components` incluye `src/**/*.test.tsx`).

Si el planificador quiere ahorrarse el proyecto jsdom, la alternativa es la regla de (e) aplicada también al gancho. Yo incluiría el rango: son tres líneas y cierra la discusión.

**e) Regla de alcance en §7 T5.4.** Sustituir el criterio actual por éste:

- «código nuevo con decisiones» son `inherit-options.ts`, `record-label.ts`, y los rangos de `normalize.ts` y `hooks.ts`: cero supervivientes y cero NO COVERED.
- Los cambios en `Sheet.tsx`, `GridView.tsx`, `CommandPalette.tsx` y `SheetRelations.tsx` son una llamada sin ramas a una función ya mutada. No se mutan; los cubren las pruebas de componente y `e2e/proveedores.e2e.ts`.
- `demo/**` y `scripts/**` son datos y dobles de la demo, no dominio (§5 de `docs/FORMA-DE-TRABAJO.md`: «sobre el dominio tocado»). Tampoco se mutan.
- Un mutante equivalente se enumera con fichero, línea, tipo y la razón de la equivalencia. No se deja sin explicar.

La exclusión de los `.tsx` y de la demo es mi lectura de «dominio tocado», no algo que el juez haya dicho. Por eso conviene dejarla declarada y razonada en el plan.

### 2. Menores: corregir el texto tal cual

- **`loading` de `useLookupLabel`.** La fórmula es `loading = Boolean(api && id && label === undefined && !resolved)` (`src/fields/hooks.ts:60-86`, comprobado). Sin lookup pero con valor, el efecto no corre y `loading` queda en `true` para siempre. Sin valor, `id` es `undefined` y `loading` es `false`. Por eso `lookupArgsOf` devuelve `value: undefined` cuando no hay lookup, y ya no hace falta ignorar el `loading`. Añadir a §7 T2 un caso que lo fije: sin lookup, `loading === false` en el primer pintado y en los siguientes.
- **Tipos.** `FieldDefExt`, `ColumnDefExt` y `SectionDefExt` ya se exportan desde `src/config/types.ts:32,39,49` (comprobado). `inherit-options.ts` los importa de `./types`. Quitar del plan la frase «exportándolos si la firma los necesita».
- **Ruta a `wellknown.go`.** Usar `fileURLToPath(new URL('../../../../contexts/hr/domain/wellknown.go', import.meta.url))` desde `src/config/demo-humo.test.ts`. Los cuatro niveles son `config → src → react → front → raíz` (comprobado).
  - La prueba empieza con `expect(existsSync(ruta), 'falta contexts/hr/domain/wellknown.go: esta prueba depende del árbol de Go').toBe(true)`.
  - También exige que la expresión regular extraiga exactamente 6 identificadores, para que un cambio de formato en Go falle con un mensaje claro y no con una lista vacía.
  - En «Para BACKLOG.md», una fila: la prueba depende del árbol de Go y hay que revisarla en la separación framework/ERP (`docs/plan/SEPARACION-FW-ERP.md`).

### 3. Coherencia interna antes de entregar

El juez volverá a leer el plan entero. Tres cosas que revisar:

- **§0.** Añadir una fila por cada uno de los cuatro hallazgos de esta vuelta, con su resolución, como en la vuelta 2.
- **§5.2, tabla de llamadas, y §6 (T2, T5).** Deben nombrar las mismas funciones puras y los mismos ficheros de prueba que §7. Si aparece `record-label-hook.test.tsx`, tiene que estar en los ficheros de T2 y en el `include` del proyecto jsdom de StrykerJS.
- **§7 T5.4, `mutate`.** Lista final: `src/config/inherit-options.ts`, `src/fields/record-label.ts`, `src/config/normalize.ts:<rango>` y `src/fields/hooks.ts:<rango>`. Proyectos: `unit` (node) con `inherit-options.test.ts`, `demo-humo.test.ts` y `record-label.test.ts`; `components` (jsdom) con la prueba del gancho.

No hace falta ninguna decisión de Javier ni cambia el reparto ni los modelos.

Rutas consultadas: `C:/Git/Paranoia/Karpo.Fw.Go/.claude/worktrees/humo-front/front/react/src/fields/hooks.ts`, `.../src/config/normalize.ts`, `.../src/config/types.ts`, `.../vitest.config.ts`, `.../src/detail/Sheet.tsx`, y `C:/Git/Paranoia/Karpo.Fw.Go/.claude/worktrees/humo-front/docs/FORMA-DE-TRABAJO.md` (§5 y §8).

## constructor

- En la ejecución en vivo contra Go, el nombre accesible de la fila de un proveedor queda vacío («Seleccionar la fila ») hasta que la fila se vuelve a pintar, porque la etiqueta del party llega a la caché después de pintar la fila. El plan aceptó este riesgo (D2) y antes salía el UUID. ¿Basta con anotarlo para BACKLOG y B-7, o el juez de UX lo tratará como incumplimiento de WCAG 4.1.2 y conviene hacer ya que GridView repinte la fila cuando la caché de lookups reciba la etiqueta?

**Recomendación: arreglarlo ya en esta rama, no dejarlo sólo en BACKLOG/B-7.** Es un cambio pequeño, y sin él el arreglo del fallo 3 queda a medias en la cuadrícula.

## Lo que es seguro (leído en el código)

- **El nombre no se corrige solo.** `GridRow` está memoizada (`src/grid/GridRow.tsx:49`) y `env.rowLabel` es un `useCallback` que sólo depende de `config` (`src/grid/GridView.tsx:371`). La caché de lookups es un `Map` de módulo sin suscripción (`src/fields/lookup-cache.ts:5`). La celda sí se repinta por su propio `useLookupLabel`, pero la fila no: si el usuario no toca esa fila, el nombre vacío dura indefinidamente.
- **Afecta a dos controles por fila:** la casilla (`GridRow.tsx:128`, «Seleccionar la fila ») y el menú de acciones (`GridRow.tsx:170`, `actions.open`).
- **Si el `GET /api/parties/{id}` falla, queda vacío para siempre.** `resolveLookupLabel` traga el error y devuelve `undefined`; `rowLabelOf` cae a `row.name`, que el DTO de proveedor no trae (B-7).
- **En sentido estricto no es un incumplimiento de 4.1.2 y axe no lo marcará.** El control tiene nombre («Seleccionar la fila») y rol; axe sólo falla con nombre vacío.

## Mi opinión sobre el juez de UX

- Lo razonable es que lo marque igualmente, pero por otro criterio: 25 casillas y 25 menús con el mismo nombre no describen su propósito (2.4.6, nivel AA). Su guía pide AAA donde sea posible y probar con teclado y lector.
- Además lo vería como defecto funcional: el nombre depende de si la fila se ha repintado o no, y eso no es defendible como «riesgo aceptado» cuando el arreglo cuesta unas líneas.
- El argumento «antes salía el UUID» no ayuda: el UUID al menos era único por fila. Para un lector de pantalla, ahora es una regresión parcial en distinguibilidad.

## Cómo hacerlo (orientación, el código es del constructor)

Opción sencilla: **que cada `GridRow` use el gancho que ya existe**, sin tocar la caché ni `GridView`.

- En `GridRow`, llamar a `useRecordLabel(row, env.config)` (`src/fields/hooks.ts:89`) y usar `state.label ?? env.rowLabel(row)` en los dos `aria-label`.
- **No añade peticiones:** `resolveLookupLabel` comparte la promesa en curso por id (`pending`, `lookup-cache.ts:121`), y la celda ya la ha lanzado.
- **Sólo repinta esa fila:** el `setFetched` es estado local de la fila.
- **No cuesta nada en las demás entidades:** con `NO_LOOKUP` el efecto sale en la primera línea.
- `labelForRowId` (`GridView.tsx:414`) no necesita cambio: lee la caché en el momento del evento.

Descarto dos alternativas:

- **Suscripción global en `lookup-cache` con `useSyncExternalStore` en `GridView`:** cambiaría `env` y repintaría todas las filas una vez por etiqueta que llega (25 veces por página), contra el propósito del `memo`.
- **Texto de reserva por posición («fila 3»):** obliga a claves nuevas en es, en y ar, y `aria-rowindex` ya da la posición al lector.

## Prueba

Ampliar `src/grid/GridRowLabel.test.tsx` con un caso que falle antes y pase después:

- API cuyo `get` del party se resuelve después del primer pintado.
- Sin ninguna interacción, esperar a que el `aria-label` de la casilla y el del menú de acciones contengan el nombre del party.

Las líneas nuevas están en un `.tsx` fuera del `mutate` de StrykerJS; con el criterio ya escrito en `03-construccion.md` (una llamada sin ramas a una función ya mutada) basta esa prueba de componente.

## Avisos

- **Presupuesto del bundle:** el margen es de 1,9 kB (`03-construccion.md`, tabla de comandos). Reutilizar el gancho son pocos bytes, pero hay que repasar `npm run check`.
- **Lo que sigue yendo a BACKLOG y B-7:** el nombre genérico durante la carga (transitorio) y, sobre todo, cuando el GET falla (permanente). La salida de fondo sigue siendo `supplierName` en el DTO. Conviene reescribir el apunte «Riesgo D2, visto en vivo» de `docs/trabajo/front-humo-config/03-construccion.md` para que diga exactamente eso y no «la fila no se vuelve a pintar».
- **No he ejecutado nada:** la respuesta sale de leer el código, no de reproducirlo en la instancia en vivo.

## juez-construccion

- Para el orquestador: los apuntes de «Para BACKLOG.md» de docs/trabajo/front-humo-config/03-construccion.md tienen que pasar a BACKLOG.md al fusionar, porque esta tarea no podía tocar ficheros fuera de front/react/ y de docs/trabajo/. Son D6 (nombres de sala truncados, demo/data/dataset.mjs:335), los riesgos D1 y D2, que demo-humo.test.ts lee contexts/hr/domain/wellknown.go y queda pendiente de revisar en la separación FW/ERP, y las 25 peticiones GET /api/parties/{id} por página (B-7).
- Comprobado por el juez sobre e007228, en front/react. npm run check pasó todo hasta el presupuesto (1700 pruebas unit+components, 176 de contrato, margen de 1,9 kB). Su pack:check falló una vez porque faltaba dist/types/index.d.ts: otro proceso reconstruyó dist/ en la misma carpeta a la vez (los ficheros de dist tienen hora 16:54:43-52). Repetido en solitario, build:lib y pack:check dan verde (330 ficheros). Otras comprobaciones: GridRowLabel.test.tsx y record-title.test.tsx, 7 de 7; e2e proveedores.e2e.ts e ingles.e2e.ts, 24 de 24. Cobertura de líneas: inherit-options.ts y record-label.ts 100 %, GridRow.tsx 100 %, hooks.ts 96,4 %, normalize.ts 94,4 %, Sheet.tsx 91,1 %, GridView.tsx 97,2 %, CommandPalette.tsx 83,0 %, total 95,07 %.
- Mutación: no se repitió StrykerJS, porque con inPlace:true reescribe src/ mientras está en marcha el Vite vivo de la misma carpeta. Sí se verificó el informe reports/mutation/front-humo.html (16:28): 176 mutantes, los 176 Killed. Los ficheros mutados no cambian desde su restauración a las 16:26:49, y GridRow.tsx (vuelta 2) no está en el alcance. Esto es coherente con el criterio aplicado a los sitios de llamada.
- La rama tiene dos commits (89cfa40 y e007228), no el «commit único» que pedía la tarea. CLAUDE.md lo admite (los arreglos posteriores van en commits nuevos, sin reescribir) y no hay push. Si el orquestador quiere uno solo, que lo decida al fusionar.
- Contraste con Go hecho por el juez. PositionDTO.status es el UUID del estado (p.Status().String()), y OpenPosition acepta status como UUID, así que el cambio de seed-karpo.mjs encaja con Go. No se ha probado en vivo, porque la base viva se sembró con la siembra antigua. withholdingRate 0..50 con dos decimales coincide con el dominio de purchases.

Respuesta del asesor a la consulta de juez-construccion (tarea front-humo-config, rama fix/front-react-humo, e007228)

Recomendación general: ninguno de los cinco puntos impide aprobar. Hay dos cosas que conviene cerrar antes de fusionar (puntos 3 y 5), y las dos son baratas.

1. Apuntes de «Para BACKLOG.md»
- Recomendación: no es un hallazgo contra el constructor. El orquestador los pasa a BACKLOG.md en un commit nuevo sobre esta misma rama antes de fusionar, no después en main. Así se cumple el criterio «BACKLOG.md cambia en la misma rama» (docs/FORMA-DE-TRABAJO.md §5) y la regla de no empujar a main.
- Seguro: la tarea limitaba los ficheros a front/react/ y docs/trabajo/front-humo-config/, así que el constructor no podía hacerlo.
- Dónde irían, en mi opinión: D6 y los riesgos D1/D2 en la sección de front de BACKLOG.md; la dependencia de demo-humo.test.ts respecto a contexts/hr/domain/wellknown.go, además, como una línea en docs/plan/SEPARACION-FW-ERP.md (esa prueba se rompe el día que front/react y contexts/ vivan en repositorios distintos; falla con un mensaje explícito, no en silencio: src/config/demo-humo.test.ts:18-19). Las 25 peticiones por página ya están en B-7 de front/react/docs/PETICIONES-BACKEND.md; en BACKLOG basta la referencia.

2. Batería y el fallo aislado de pack:check
- Recomendación: darlo por verde. La causa (dos procesos reconstruyendo dist/ en la misma carpeta) está explicada y la repetición en solitario pasa.
- Opinión: merece una línea en BACKLOG: «npm run check no se puede ejecutar dos veces a la vez en la misma carpeta (build:lib y pack:check comparten dist/)». Con el arnés, el constructor y el juez coinciden en la carpeta, así que volverá a pasar.

3. Mutación no repetida y GridRow.tsx fuera del alcance
- Recomendación: aceptar el informe de 176/176 como evidencia válida (ficheros sin cambios desde la restauración), pero corregir una afirmación de 03-construccion.md: la línea de la vuelta 2 no es «una llamada sin ramas».
- Seguro (leído en el diff): front/react/src/grid/GridRow.tsx:85 es `useRecordLabel(row, env.config).label ?? env.rowLabel(row)`. El `??` es una rama, y StrykerJS la mutaría (operador lógico, `??` por `&&`). Los otros sitios de llamada (Sheet.tsx, CommandPalette.tsx, SheetRelations.tsx, GridView.tsx) sí son llamadas sin ramas nuevas.
- Mi análisis de ese mutante (opinión razonada, no medida): con `&&`, cuando hay etiqueta se devuelve `env.rowLabel(row)`, que en entidades sin lookup da la misma cadena y en entidades con lookup lee la caché que la resolución acaba de llenar; cuando no hay etiqueta se devuelve undefined en vez de la reserva. Sólo se distingue en una entidad sin lookup cuyo displayField venga vacío (la reserva es row.name o row.id, src/fields/record-label.ts:86-91). No he visto una prueba de fila que cubra ese caso, así que es probable que el mutante sobreviviera.
- Dos salidas, a elegir por el juez:
  a) (la que recomiendo) Pedir una prueba pequeña en GridRowLabel.test.tsx: entidad sin lookup, fila con displayField vacío, y el nombre accesible de la casilla cae a row.name o row.id. Mata el mutante por razonamiento y cubre un caso negativo real. Es un commit nuevo de pocas líneas.
  b) Medirlo: añadir `src/grid/GridRow.tsx:85` a `mutate` y ejecutar StrykerJS en otro worktree del mismo commit (git worktree add + npm ci), no en esta carpeta. Un worktree completo tiene contexts/ y front/angular/, así que `inPlace: true` funciona allí sin tocar el Vite vivo. Es más caro (npm ci) y da el mismo resultado si antes se hace (a).
- No lo veo como motivo de suspenso si se hace (a) o se deja escrito como «no medido, con este análisis»: el criterio habla de «dominio tocado» y esto es cableado de interfaz. Lo que no debe quedar es la frase «sin ramas».

4. Dos commits en vez de uno
- Recomendación: dejarlos. Seguro: CLAUDE.md, «Git», dice «un commit al abrirla; los arreglos posteriores van en commits nuevos, sin reescribir lo empujado», y la fusión es con `gh pr merge --merge`, que conserva ambos. El segundo commit es la vuelta 2, es decir, un arreglo posterior. Aplastarlos sería legal (no hay push), pero no aporta nada y pierde la traza de la vuelta.

5. seed-karpo.mjs: el estado del puesto como UUID, sin probar en vivo
- Seguro (comprobado en el código): contexts/hr/application/positions.go:245-246 interpreta `status` como UUID con parseID; contexts/hr/domain/position.go:95 sólo admite Active, Budgeted y Pending Approval al abrir; los UUID de contexts/hr/domain/wellknown.go:12-17 coinciden con la constante ACTIVE_POSITION_STATUS de front/react/scripts/seed-karpo.mjs:27; y demo/data/dataset.mjs:743-771 pone en `status` el ID del catálogo. Además, un fallo en un puesto no tumba la siembra: `each` (seed-karpo.mjs:158-168) lo anota en siembra.json y sigue. El riesgo es acotado: como mucho, tres puestos sin crear y sus dependientes omitidos.
- Lo que no está comprobado: que el POST real devuelva 201 con ese cuerpo. No hay prueba unitaria de seed-karpo.mjs y e2e/local.e2e.ts sólo corre con KARPO_LOCAL=1.
- Recomendación: no bloquea, pero se puede cerrar barato antes de fusionar, sin parar ni relanzar nada: un POST /api/hr/positions contra el Go vivo (el SQLite es temporal y desechable) con una unidad y un tipo existentes y `status: "20000000-0000-0000-0001-000000000006"` (Budgeted), y comprobar 201 y que el GET devuelve ese status. Añade un puesto de más a una base desechable, nada más.
- Alternativa completa (opinión: sólo si el orquestador quiere el recorrido entero): `KARPO_LOCAL=1 npm run test:e2e -- e2e/local.e2e.ts` desde OTRO worktree. Los puertos no chocan (karpo-local.mjs busca puertos libres, líneas 98 y 145), pero desde esta misma carpeta sobrescribiría .karpo-local/credenciales.json y pids.json de la instancia viva.
- La coincidencia de withholdingRate (0 a 50, dos decimales) con el dominio de purchases la doy por buena con lo que dice el juez; no la he vuelto a leer.

Otros dos apuntes para el veredicto
- Dependencias: @stryker-mutator/core y @stryker-mutator/vitest-runner 10.1.1 entran como devDependencies de front/react. Seguro: no viola CLAUDE.md (la regla habla de go.mod) y docs/FORMA-DE-TRABAJO.md §8 lo prevé literalmente («entra como dependencia de desarrollo de front/react en la primera tarea de front que mida la mutación»). Conviene que el orquestador se lo cuente a Javier como hecho consumado y que actualice §8, que aún dice «todavía no está instalado» (ese fichero está fuera del alcance de la tarea).
- `inPlace: true` reescribe src/ mientras corre. Opinión: debe quedar escrito en §8, junto al comando, que StrykerJS del front no se ejecuta en una carpeta con Vite en marcha ni a la vez que npm run check; se usa un worktree aparte.

Ficheros consultados
- C:/Git/Paranoia/Karpo.Fw.Go/.claude/worktrees/humo-front/docs/FORMA-DE-TRABAJO.md
- C:/Git/Paranoia/Karpo.Fw.Go/.claude/worktrees/humo-front/docs/trabajo/front-humo-config/03-construccion.md
- C:/Git/Paranoia/Karpo.Fw.Go/.claude/worktrees/humo-front/front/react/src/grid/GridRow.tsx
- C:/Git/Paranoia/Karpo.Fw.Go/.claude/worktrees/humo-front/front/react/src/grid/GridRowLabel.test.tsx
- C:/Git/Paranoia/Karpo.Fw.Go/.claude/worktrees/humo-front/front/react/src/fields/record-label.ts
- C:/Git/Paranoia/Karpo.Fw.Go/.claude/worktrees/humo-front/front/react/scripts/seed-karpo.mjs
- C:/Git/Paranoia/Karpo.Fw.Go/.claude/worktrees/humo-front/front/react/scripts/karpo-local.mjs
- C:/Git/Paranoia/Karpo.Fw.Go/.claude/worktrees/humo-front/front/react/stryker.front-humo.config.mjs
- C:/Git/Paranoia/Karpo.Fw.Go/.claude/worktrees/humo-front/contexts/hr/application/positions.go
- C:/Git/Paranoia/Karpo.Fw.Go/.claude/worktrees/humo-front/contexts/hr/domain/position.go
- C:/Git/Paranoia/Karpo.Fw.Go/.claude/worktrees/humo-front/contexts/hr/domain/wellknown.go

No he ejecutado pruebas ni he modificado nada: todo lo anterior sale de leer el repositorio.
