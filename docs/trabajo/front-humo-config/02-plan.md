# Plan: front-humo-config (vuelta 3, con los hallazgos del juez y las directrices del asesor)

Base: worktree `C:/Git/Paranoia/Karpo.Fw.Go/.claude/worktrees/humo-front`, rama `fix/front-react-humo`, sobre `origin/main` 0ab9cf2. Las rutas son relativas a `front/react/` salvo que se diga otra cosa. Sólo se tocan `front/react/` y `docs/trabajo/front-humo-config/`. Al final se hace un único commit en la rama, sin push.

El diseño (D1 a D6) no cambia respecto a la vuelta 2. Esta vuelta saca todas las decisiones nuevas a funciones puras, ajusta el alcance de la mutación al código nuevo y corrige tres detalles del texto.

## 0. Qué cambia respecto a las vueltas anteriores

### Vuelta 3 (hallazgos del juez)

| Hallazgo | Cómo queda resuelto |
|---|---|
| **BLOQUEA**: el plan exige cero supervivientes y cero NO COVERED en el código nuevo, pero `mutate` deja fuera `useRecordLabel` y las líneas nuevas de `normalize.ts` | Se aplican las dos opciones del juez. **(1)** Todas las decisiones de D2 pasan a funciones puras de `src/fields/record-label.ts`: `lookupArgsOf`, `recordLabelState`, `titleOf`, `rowLabelOf` y `recordLabelOr` (§5.2). Con eso `useRecordLabel` queda en dos líneas sin ramas, y los cuatro sitios de llamada en una llamada. Los avisos de D1 se construyen en `inherit-options.ts`: cada herencia trae ya `path` y `message` (§5.1). **(2)** Se mutan además, por rango, las líneas nuevas de `normalize.ts` y de `useRecordLabel` en `hooks.ts`. `vitest.stryker-humo.config.ts` lleva un segundo proyecto, `components` (jsdom), con la prueba del gancho. La regla de alcance queda escrita en §7 T5.4 |
| Menor: el `loading` de `useLookupLabel` | Fórmula real: `loading = Boolean(api && id && label === undefined && !resolved)` (`src/fields/hooks.ts:83`). Sin lookup **y con valor**, el efecto no corre y `loading` se queda en `true` para siempre. Sin valor, `id` es `undefined` y `loading` es `false`. Por eso `lookupArgsOf` devuelve `value: undefined` cuando no hay lookup. Una prueba fija que `loading === false` en el primer pintado y en los siguientes |
| Menor: `FieldDefExt` y `SectionDefExt` | Ya se exportan desde `src/config/types.ts` (`:32`, `:39` `ColumnDefExt` y `:49`). `inherit-options.ts` los importa de `./types`. No se exporta nada nuevo |
| Menor: ruta de `wellknown.go` | `fileURLToPath(new URL('../../../../contexts/hr/domain/wellknown.go', import.meta.url))` desde `src/config/demo-humo.test.ts` (`config → src → react → front → raíz`). La prueba falla con un mensaje claro si el fichero no existe o si la expresión regular no extrae exactamente 6 identificadores. Se anota en «Para BACKLOG.md» que depende del árbol de Go y que hay que revisarla en la separación framework/ERP (`docs/plan/SEPARACION-FW-ERP.md`) |

### Vuelta 2 (sigue en pie)

| Hallazgo | Resolución |
|---|---|
| `labelOf` asíncrono en `createLabelBatcher` (`src/api/hooks.ts`) | **Fuera del alcance.** No se toca `src/api/hooks.ts` ni `src/api/label-batcher.test.ts`. Ninguna pantalla usa el `useLookupLabel` de `src/api` (sólo se exporta en `src/api/index.ts:59`), y ninguna configuración tiene `lookupEntity: "supplier"`. Se anota en B-7 (§5.6). No cambia la API pública del paquete |
| MSW: dos decimales | La retención se valida con su propia expresión, `/^\d+(\.\d{1,2})?$/`, y hay un caso negativo `'15.555'` → 422. `isDecimal` no cambia |
| `getIn` | Se mueve a `src/fields/record-label.ts` y `src/detail/form-model.ts` la reexporta. No hay ciclo |
| Mutantes vivos de código anterior | Van al apartado «Para BACKLOG.md» de `03-construccion.md`, con fichero, línea, tipo y herramienta |

Comprobado en esta vuelta:

- `warn(ctx, path, message, severity = 'warn')` está en `normalize.ts:84`.
- El bloque que cambia en `normalize.ts` va de `:1340` (`inheritFromForm`) a `:1374` (`displayField`). La reserva actual es `columns.find((c) => c.kind === 'text')?.field` (`:1371`).
- `GridView.rowLabel` (`:370-377`) lee con `readField` (`src/grid/model.ts:63`): primero la clave literal y después la ruta con punto. Hoy hace `readField(...) ?? row.name ?? row.id` y devuelve `''` si es nulo.
- La paleta (`CommandPalette.tsx:214`) lee `rows[0]?.[displayField]` sin ruta. `SheetRelations.tsx:81,145` y `Sheet.tsx:466-470` usan `getIn`.
- `src/fields/lookup-cache.ts` exporta `cachedLookupLabel`, `rememberLookupLabel`, `clearLookupCache` y `resolveLookupLabel`. Las pruebas vacían la caché con `clearLookupCache()`.
- `vitest.config.ts`: el proyecto `components` es jsdom, incluye `src/**/*.test.tsx` y usa `setupFiles: ['src/test/setup.ts']`.
- §8 de `docs/FORMA-DE-TRABAJO.md`: StrykerJS (Apache-2.0) entra como dependencia de desarrollo en la primera tarea de front que mida la mutación.

Comprobado en vueltas anteriores, y sigue en pie:

- `filterable` de las columnas se ignora (`src/config/compat.ts:151`).
- `normalize.ts` sólo lee `min` y `max` del campo (`:509-510`).
- Go crea los puestos `Active` salvo que el alta diga otro `status` (`contexts/hr/application/positions.go:19,245`). Sólo admite `Active`, `Budgeted` y `Pending Approval` (`position.go:95`). «Vacant» se deduce.
- Las claves `entities.position.status.*` de `demo/config/i18n/{es,en,ar}.json` están escritas a mano.
- La tabla de `docs/COMPATIBILIDAD-CONFIG.md` se genera desde `src/config/compat.ts` (`compat.test.ts:129`).
- La rama de los mapas (b2-front-mapas) añade StrykerJS 10.1.1, `stryker.config.mjs` y `vitest.stryker.config.ts`, y toca `dataset.mjs`, `.gitignore` y `docs/LICENCIAS.md`.

## 1. Contextos delimitados afectados

| Contexto | Cambio | Dónde |
|---|---|---|
| **Ninguno del backend** (purchases, assets, facilities, reference, hr) | Ninguno. D-1 y D-127: lo común es el contrato HTTP. Lo que falta va como petición | `docs/PETICIONES-BACKEND.md` (B-7, B-24) |
| **Front React: configuración** (capa anticorrupción) | El normalizador hereda `kind` y `options` de los campos cerrados de `form` hacia el detalle y la columna (fallos 1 y 2a). La reserva de `displayField` se fija antes de heredar | `src/config/inherit-options.ts` (nuevo), `src/config/normalize.ts` |
| **Front React: campos y presentación** | Funciones puras dan la etiqueta de un registro y resuelven el `displayField` cuando es un lookup, con la caché de lookups que ya existe (fallo 3). Sólo en pantallas: ficha, fila, paleta y relaciones | `src/fields/record-label.ts` (nuevo), `src/fields/hooks.ts`, `src/detail/form-model.ts` (reexporta `getIn`), `src/detail/Sheet.tsx`, `src/grid/GridView.tsx`, `src/shell/CommandPalette.tsx`, `src/detail/SheetRelations.tsx` |
| **Demo y su configuración** | (1) La retención pasa a `decimal`. (2) El MSW la limita a 0-50 y dos decimales, como Go. (3) Puestos se alinea con los seis estados de Go. (4) La semilla envía `status` cuando el alta no es `Active` | `demo/config/manifest.json`, `demo/mocks/entities.ts`, `demo/config/entities/position.config.json`, `demo/data/dataset.mjs` (+ `.d.mts` si cambia el tipo), `demo/mocks/catalog-i18n.ts`, `demo/config/i18n/{es,en,ar}.json`, `scripts/seed-karpo.mjs` |

**Fuera de alcance, a propósito:** `src/api/hooks.ts` (`createLabelBatcher`, `labelOf`, `useLookupLabel` de `src/api`).

## 2. Artefactos y patrones de obligado cumplimiento

**Contratos DDD del framework (`pkg/domain`, `pkg/application`).** No aplican: la tarea no toca Go. No hay agregados, eventos, comandos, permisos, migraciones ni rutas HTTP nuevas. Sus equivalentes en el front se respetan así:

| Contrato del framework | Equivalente en el front | Cómo se respeta |
|---|---|---|
| Vocabulario: valor frente a etiqueta | `FieldDef.kind` + `options: OptionDef[]` (`src/contracts/config.ts`) | Se reutiliza tal cual. No se cambia `src/contracts` |
| CQRS: lecturas | `resolveLookupLabel` y `cachedLookupLabel` sobre `src/fields/lookup-cache.ts` | Las etiquetas se resuelven **sólo** con esa caché, mediante `useLookupLabel` de `src/fields/hooks.ts`. No hay llamadas nuevas a `api.get` ni rutas nuevas |
| Escrituras, idempotencia, transacción | Sin cambios. Al editar se envía la clave (`fixed-asset`), no la etiqueta | `codecs.ts:345-360`: `select` guarda `option.value` |
| Permisos | Sin cambios | — |
| Capa anticorrupción (Evans, cap. 14) | `normalizeEntityConfig` | La herencia se hace allí, no pantalla por pantalla |
| API pública del paquete (la que consume Theros) | `src/*/index.ts` | **No cambia.** Ni `record-label.ts` ni `useRecordLabel` se exportan, y `src/api` no se toca. No hay que avisar a «Orquestador Theros» |

**Desviaciones:** ninguna. React hereda de `form` y Karpo C# no lo hace en el detalle (`detail-field-config.service.ts:58-90`). Es la misma extensión propia que M-8, ya documentada en `docs/COMPATIBILIDAD-CONFIG.md` («Herencia de pistas»).

**Patrones obligatorios:**

- *Datos de referencia* (AG Grid, `refData`): se guarda la clave y se muestra la etiqueta (`select` + `options`).
- *Enumeración con una sola fuente* (JSON Schema `oneOf`/`const`/`title`): las opciones salen sólo de `form` y se copian con `structuredClone`.
- `Intl.NumberFormat` (ECMA-402): basta con `kind: decimal` y `format: "0.00"`.
- WCAG 2.2: 2.4.6 y 4.1.2 (ni el título ni el nombre accesible de la fila son un UUID) y 3.1.2 (valores en el idioma de la interfaz).
- *Núcleo funcional, capa imperativa fina*: las decisiones viven en funciones puras y los ganchos y componentes sólo las llaman. Así se prueban y se mutan en node.

## 3. Librerías de terceros

| Necesidad | Candidatas | Coste | Complejidad | Funcionalidad | Licencia | Elegida |
|---|---|---|---|---|---|---|
| Resolver la etiqueta del `displayField` | (a) la caché propia `lookup-cache.ts` + `useLookupLabel` de `src/fields`; (b) una consulta nueva de TanStack Query (ya es dependencia) | (a) 0; (b) 0, con código duplicado | (a) baja; (b) dos cachés para lo mismo | Iguales | (b) MIT | **(a)** |
| Formato decimal local | (a) el códec `decimal` existente (Intl); (b) numeral.js u otra | (a) 0; (b) peso en el presupuesto | (a) ninguna | (a) basta | (b) MIT | **(a)** |
| Pruebas de mutación del front | (a) StrykerJS `@stryker-mutator/core` + `vitest-runner` 10.1.1; (b) no medir | (a) sólo desarrollo | (a) dos ficheros de configuración | (a) la exige el juez (§5) | Apache-2.0 | **(a)**, con las mismas versiones exactas que la rama de los mapas |

No hay dependencias nuevas de ejecución ni cambia ningún `go.mod`.

## 4. Consecuencias de cada decisión (tres niveles)

**D1. Herencia de `kind` y `options` desde `form`, con regla estrecha** (fallos 1 y 2a)

1. **Contextos y pantallas.**
   - Proveedores, `category`: el detalle editable pasa a selector y la columna muestra la etiqueta («Inmovilizado (21x)»).
   - Activos, `class`: el detalle (de sólo lectura) y la columna muestran la etiqueta.
   - Ninguna otra entidad cambia. Una prueba lo fija.
2. **Artefactos.**
   - La celda de `category` en la cuadrícula se edita en línea con selector, porque `column.editable` sale del campo de `form` y `:1362` sólo excluye `badge`. Ya no se puede teclear una categoría inválida.
   - El pegado en la celda pasa por `select.parse`, por valor o por etiqueta.
   - El organigrama no cambia: ni Proveedores ni Activos tienen vista de árbol.
   - Hay avisos `info` nuevos en el informe del manifiesto. Hay que revisar las pruebas que cuentan avisos (`manifest.test.ts`, `icons.contract.test.ts`, `normalize.test.ts`).
3. **Librerías y riesgos.**
   - Sin librerías.
   - Riesgo 1: la reserva de `displayField` cambiaría en una entidad sin `displayField` explícito. Se evita guardando la reserva antes de heredar.
   - Riesgo 2: si Go añade una categoría, se verá cruda y no pasará la validación al editar. Hoy las listas coinciden (`invoice.go:33-42`, `asset.go:40-…`).
   - Riesgo 3: en árabe faltan las claves `options.*` de proveedor y activo. Caen al inglés (reserva `ar → en`).

**D2. Etiqueta de registro con funciones puras, que resuelve el lookup del `displayField` sólo en las pantallas** (fallo 3)

1. **Contextos y pantallas.**
   - Proveedores: el título de la ficha, el nombre accesible de cada fila, la pista de la paleta y las relaciones muestran el nombre del party.
   - Las demás entidades no cambian, salvo un caso límite: si el `displayField` de texto viene vacío (`''`), el título de la ficha y la pista de la paleta muestran `row.id` en vez de nada. La fila de la cuadrícula se queda exactamente como hoy.
2. **Artefactos.**
   - Mientras la etiqueta carga, el título muestra el nombre de la entidad («Proveedor»), nunca el UUID.
   - Si la carga falla, `resolveLookupLabel` deja la etiqueta en `undefined` y `loading` pasa a `false`: se muestra `row.id`, como hoy.
   - `rowLabelOf` es síncrono y lee la caché, que la columna lookup `supplier` ya llena con la misma `LookupDef` (party/id/name). No lanza peticiones.
   - `createLabelBatcher` y `labelOf` (`src/api/hooks.ts:113-116`) no cambian. Si un día otra entidad tuviera un lookup a `supplier`, su etiqueta sería el UUID. Queda anotado en B-7.
3. **Librerías y riesgos.**
   - Sin librerías.
   - La ficha hace, como mucho, un GET más por registro abierto, a través del agrupador de la caché. Si la cuadrícula ya tenía la etiqueta, ninguno.
   - Riesgo aceptado y anotado: si la caché aún no tiene la etiqueta, el nombre accesible de la fila queda en `row.name` o vacío hasta el siguiente pintado.
   - `displayLookupOf` recorre la configuración en cada llamada (columnas, detalle, formulario). Son decenas de elementos por fila: no se memoriza.
   - La salida de fondo es `supplierName` en el DTO (B-7).

**D3. `withholdingRate` como `decimal`, con `format: "0.00"`, `min: 0` y `max: 50`, mediante el overlay del manifiesto** (fallo 4)

1. **Contextos y pantallas.** Proveedores muestra «15,00» en es y «15.00» en en. El formulario y el detalle validan de 0 a 50 antes de enviar, como Go (`supplier.go:68-69`).
2. **Artefactos.**
   - El valor sigue viajando como cadena decimal canónica (`codecs.ts:3`).
   - El MSW (`demo/mocks/entities.ts:775`) exige de 0 a 50 **y como mucho dos decimales**, con el mensaje «from 0 to 50, with two decimals».
   - El códec no limita los decimales al escribir. Un `15.555` lo rechaza el servidor con 422, igual que Go, y el formulario muestra el error del campo. Es el camino que ya siguen los demás importes.
3. **Librerías y riesgos.** Sin librerías. Riesgo: una prueba de la demo con una retención mayor de 50 o con más de dos decimales. El conjunto de datos sólo usa 0, 7 y 15 (`dataset.mjs:548`).

**D4. Puestos con los seis estados de Go; la insignia y el filtro van sobre `status` (el identificador)** (fallo 2c)

1. **Contextos y pantallas.**
   - Con Go real, la insignia muestra «Activo» y el filtro funciona (hoy no devuelve nada).
   - En la demo, los puestos pasan a `Active`, salvo tres que se crean `Budgeted` o `Pending Approval`, para que se vean al menos dos estados.
   - Las vacantes bajan de 7 a 4, porque en Go sólo es vacante un puesto activo sin titular.
2. **Artefactos.** Cambian juntos:
   - `position.config.json` (columna, detalle, filtro y `badgeField` del árbol);
   - `dataset.mjs`, `catalog-i18n.ts` y `seed-karpo.mjs`;
   - los diccionarios es, en y ar;
   - `scripts/demo-handlers.test.mjs:547-549` y `e2e/ingles.e2e.ts:300-303`;
   - si cuentan vacantes, `scripts/demo-dataset.test.mjs` y `e2e/organigrama.e2e.ts`.
3. **Librerías y riesgos.**
   - Sin librerías.
   - Riesgo de conflicto con la rama de los mapas en `dataset.mjs`: sólo se toca el bloque de puestos (`:715-760`).
   - Los identificadores quedan fijados contra `contexts/hr/domain/wellknown.go` con una prueba de contrato. Esa prueba depende del árbol de Go: en la separación framework/ERP habrá que revisarla (anotado).

**D5. `typeName` de Instalaciones y Delimitaciones, y los nombres de países y festivos** (fallo 2b y observaciones)

1. Con Go real se siguen viendo en inglés. En la demo los traduce el MSW.
2. Sólo cambia `docs/PETICIONES-BACKEND.md`: B-24 recibe la evidencia del humo del 2026-11-28.
3. Sin código ni riesgo. No se mete un diccionario de nombres en el front (W3C: separar identificador y texto visible).

**D6. Nombres de sala «truncados»** (`dataset.mjs:335`)

1. Es cosmético y lo genera el propio conjunto de datos.
2. Corregirlo cambia los nombres de toda la demo: `demo-dataset.test.mjs`, pruebas e2e y capturas versionadas.
3. **Se anota y no se corrige**, en el apartado «Para BACKLOG.md» de `03-construccion.md`.

## 5. Diseño detallado

### 5.1 `src/config/inherit-options.ts` (nuevo, puro, sin React)

```ts
import type { ColumnDefExt, FieldDefExt, SectionDefExt } from './types';

export interface InheritedOptions {
  field: string;
  /** 'detail.sections[i].fields[j]' o 'grid.columns[k]' (índices normalizados). */
  path: string;
  /** Exactamente: el campo `<field>` hereda el tipo `<kind>` y sus opciones de `<from>` */
  message: string;
  from: 'form' | 'detail';
  kind: 'select' | 'multiselect';
}

/** ¿Es una fuente válida? kind select|multiselect, options no vacías, sin lookup. */
export function isClosedChoice(def: FieldDefExt): boolean;

/** ¿Puede heredar? kind === 'text', sin options (o vacías), sin lookup. */
export function canInheritChoice(def: FieldDefExt): boolean;

/** Construye el mensaje del aviso (la usa inheritChoices; se exporta para probarla). */
export function inheritMessage(field: string, kind: 'select' | 'multiselect', from: 'form' | 'detail'): string;

/**
 * Muta in situ el detalle y las columnas. Copia `kind` y `options` (con structuredClone) del homónimo
 * cerrado. Detalle: la fuente es `form`. Columna: la fuente es `form` y, si no la hay, el detalle ya
 * heredado. Si un `field` se repite en la fuente, gana el primero (como M-8). No toca `editable`,
 * `label` ni nada más. Devuelve cada herencia con su `path` y su `message` ya construidos.
 */
export function inheritChoices(
  detail: SectionDefExt[],
  columns: ColumnDefExt[],
  form: SectionDefExt[] | undefined,
): InheritedOptions[];
```

- El mensaje es exactamente: «el campo \`<field>\` hereda el tipo \`<kind>\` y sus opciones de \`<from>\`».
- La columna toma el `kind` de la fuente (`select` o `multiselect`), nunca `badge`.
- Si las `options` de la fuente traen `tone` o `icon`, se copian tal cual.
- Si `form` es `undefined` (entidad sin formulario), el detalle no tiene fuente. Las columnas sólo heredan del detalle si éste trae opciones propias.

**Cambios en `normalize.ts`** (bloque `:1340-1374`). Son dos líneas de código nuevo, juntas, y la sustitución de una expresión:

1. Justo después de `inheritFromForm(...)` (`:1340`) y antes de construir `formFields` y `detailFields`:
   ```ts
   const textFallback = columns.find((c) => c.kind === 'text')?.field; // antes de heredar
   for (const h of inheritChoices(detailSections, columns, form?.sections)) warn(ctx, h.path, h.message, 'info');
   ```
2. En el cálculo de `displayField` (`:1369-1373`), `columns.find((c) => c.kind === 'text')?.field` se sustituye por `textFallback`. Esa línea no lleva nada mutable nuevo: sólo cambia un identificador, y StrykerJS no muta identificadores. Por eso no entra en el rango de mutación (§7 T5.4).
3. `inheritFromForm` (M-8) no cambia.

### 5.2 `src/fields/record-label.ts` (nuevo, puro) y el gancho

`record-label.ts` sólo importa de `../contracts` y de `./lookup-cache`. No importa de `./hooks` (sería un ciclo), así que declara su propio tipo de estado, estructuralmente igual a `LookupLabelState`:

```ts
import type { EntityConfig, FieldDef, Row } from '../contracts';

export interface LabelState { label: string | undefined; loading: boolean }

/** Definición sin lookup (constante de módulo, congelada): con ella useLookupLabel no hace nada. */
export const NO_LOOKUP: FieldDef; // campos obligatorios de FieldDef rellenos, kind 'text', sin `lookup`

/** Lee una ruta con punto ('location.country'). Se mueve aquí desde src/detail/form-model.ts, sin cambios. */
export function getIn(source: unknown, path: string): unknown;

/**
 * Definición lookup del displayField: la primera con field === displayField, kind === 'lookup' y lookup
 * definido, buscando en este orden: columnas, secciones del detalle, secciones del formulario. Si no, undefined.
 */
export function displayLookupOf(config: EntityConfig): FieldDef | undefined;

/** Valor crudo del displayField: la clave literal si existe en la fila; si no, getIn (igual que readField). */
export function displayValueOf(row: Row, config: EntityConfig): unknown;

/**
 * Etiqueta síncrona, sin red. Sin lookup: String(valor), o undefined si es null, undefined o ''.
 * Con lookup: cachedLookupLabel(lookup, valor), o undefined si no está en la caché. Nunca el UUID.
 */
export function recordLabel(row: Row, config: EntityConfig): string | undefined;

/** Argumentos para useLookupLabel: { def: lookup, value } si el displayField es lookup y hay fila;
 *  si no, { def: NO_LOOKUP, value: undefined } (sin valor: así `loading` es false, ver §0). */
export function lookupArgsOf(row: Row | undefined, config: EntityConfig): { def: FieldDef; value: unknown };

/** Estado final: sin fila → { undefined, false }; displayField lookup → `state` tal cual;
 *  si no → { label: recordLabel(row, config), loading: false }. */
export function recordLabelState(row: Row | undefined, config: EntityConfig, state: LabelState): LabelState;

/** Título de la ficha en lectura y edición: state.label ?? (state.loading ? entityName : String(row.id)). */
export function titleOf(row: Row, entityName: string, state: LabelState): string;

/**
 * Nombre accesible de la fila. Sin fila → ''. Si el displayField es lookup: recordLabel(row, config) y,
 * si no está en caché, row.name si es cadena y si no ''. Si no es lookup, igual que hoy:
 * v = displayValueOf(row, config) ?? row.name ?? row.id; v nulo → '', si no String(v).
 */
export function rowLabelOf(row: Row | undefined, config: EntityConfig): string;

/** recordLabel(row, config) ?? fallback; sin fila, fallback. Para la paleta y las relaciones. */
export function recordLabelOr(row: Row | undefined, config: EntityConfig, fallback: string): string;
```

**`getIn`.** El cuerpo de `getIn` se mueve de `src/detail/form-model.ts:16-23` a `record-label.ts` sin cambios. `form-model.ts` lo sustituye por `export { getIn } from '../fields/record-label';`. Así `ConflictDialog.tsx:8`, `SheetField.tsx:8`, `SheetRelations.tsx:18`, `Sheet.tsx:23`, `form-model.ts:55` y `form-model.test.ts:13` no cambian su importación. No hay ciclo: `form-model.ts` ya importa de `../fields` (`:6-7`), y `src/fields` sólo importa de `src/detail` en una prueba.

**En `src/fields/hooks.ts`**, después de `useLookupLabel`, sin ramas:

```ts
/** Etiqueta del registro, resolviendo el lookup del displayField. Siempre se llama, sin condiciones. */
export function useRecordLabel(row: Row | undefined, config: EntityConfig): LookupLabelState {
  const { def, value } = lookupArgsOf(row, config);
  return recordLabelState(row, config, useLookupLabel(def, value));
}
```

- `NO_LOOKUP` es constante de módulo, así que las dependencias del efecto de `useLookupLabel` no cambian entre pintados.
- Ni `useRecordLabel` ni `record-label.ts` se añaden a `src/fields/index.ts`, que sólo exporta por nombre (`:19-20`).

**Llamadas.** Todas quedan en una llamada a una función ya mutada, sin `??` ni ternarios nuevos. Los ternarios que se citan abajo ya existen hoy.

| Sitio | Hoy | Después |
|---|---|---|
| `src/detail/Sheet.tsx:466-470` | `String(getIn(row, displayField) ?? row.id)` | Arriba del componente, sin condiciones: `const recordState = useRecordLabel(row, config)`. En lectura y edición: `row ? titleOf(row, resolve(config.name), recordState) : ''` (el ternario `row ? … : ''` ya existe). El alta no cambia |
| `src/grid/GridView.tsx:370-377` (`rowLabel`) | `readField(...) ?? row.name ?? row.id` | `useCallback((row) => rowLabelOf(row, config), [config])` |
| `src/shell/CommandPalette.tsx:214` | `String(rows[0]?.[displayField] ?? rows[0]?.id ?? '')` | `recordLabelOr(rows[0], config, String(rows[0]?.id ?? ''))` (el ternario `rows.length === 1 ? … : t(…)` ya existe) |
| `src/detail/SheetRelations.tsx:81` | `String(getIn(row, displayField) ?? row.id)` | `recordLabelOr(row, config, String(row.id))` |
| `src/detail/SheetRelations.tsx:145` | `query.data ? String(getIn(...) ?? parentId) : undefined` | `query.data ? recordLabelOr(query.data, config, parentId) : undefined` (el ternario ya existe) |
| `src/api/hooks.ts:113-116` (`labelOf`) | valor crudo | **Sin cambios** (fuera de alcance, B-7) |
| `src/shell/test-doubles.tsx:38` | — | Sin cambios (doble de prueba) |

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
- Estado de cada puesto: por omisión, `Active`; los índices 34 y 44 de `VACANT`, `Budgeted`; el 39, `Pending Approval`. Esos tres, con `vacant = false` y sin titular.
- Si `dataset.d.mts` describe el tipo, se ajusta. La traza del conjunto de datos debe seguir siendo determinista.

**Resto de la demo:**

- `demo/mocks/catalog-i18n.ts:69-76`: las entradas de los cuatro estados en español se sustituyen por los seis nombres de Go (`entry('Active','Activo','Active')`…), con sus descripciones, y se actualiza el comentario.
- `scripts/seed-karpo.mjs:334`: el alta envía `status: p.status` sólo si no es el identificador de `Active`. `fill` sólo se llama cuando hay titular, como hoy.

### 5.5 `demo/mocks/entities.ts:775`

```ts
v.require(/^\d+(\.\d{1,2})?$/.test(rate) && Number(rate) <= 50, 'withholdingRate', 'range', 'from 0 to 50, with two decimals');
```

`rate` ya es una cadena recortada (`amount`, `:397`). La expresión excluye los negativos y más de dos decimales, así que sustituye a `isDecimal(rate) && Number(rate) >= 0` en esta línea. `isDecimal` no cambia.

### 5.6 Documentación

- **`docs/COMPATIBILIDAD-CONFIG.md`, «Herencia de pistas»:** un párrafo nuevo, «Herencia de opciones», con la regla de 5.1, el aviso y la reserva de `displayField`.
- **`src/config/compat.ts:47`:** la fila `displayField` añade: «en la ficha, la fila, la paleta y las relaciones, si es un lookup se muestra su etiqueta resuelta». Después se regenera la tabla con `renderCompatTable` (lo comprueba `compat.test.ts:129`).
- **`docs/PETICIONES-BACKEND.md`:**
  - **B-7:** evidencia del 2026-11-28. Proveedores usa como `displayField` el UUID del party. Se pide `supplierName` en `SupplierDTO`, o `?expand=labels`. Además, la etiqueta que da `createLabelBatcher`/`labelOf` (`src/api/hooks.ts`) a un lookup que apunte a una entidad cuyo `displayField` sea a su vez un lookup sigue siendo el valor crudo. Hoy ninguna configuración apunta a `supplier`. Con `supplierName` se resuelve sin tocar el front. Si no llega, el arreglo del front debe resolver sólo los ids pedidos, dentro de `runPool` y con la caché de lookups, y avisar a Theros, porque cambia una API pública.
  - **B-24:** evidencia con Go real: Room, Building, Floor; Municipality; Economic Bloc (ASEAN); países y festivos de la semilla en inglés. Los estados de puesto ya se resuelven en el front con su identificador estable.
- **`docs/trabajo/front-humo-config/03-construccion.md`:** lo hecho, las medidas, la prueba que falló antes de cada arreglo, los rangos de líneas de mutación (§7 T5.4) y un apartado **«Para BACKLOG.md»** que el orquestador lleva a la raíz:
  - D6, los nombres de sala;
  - los riesgos aceptados de D1 (valor de Go fuera de la lista; árabe sin claves `options.*`) y de D2 (fila sin etiqueta en caché; `labelOf` sin resolver);
  - que `src/config/demo-humo.test.ts` lee `contexts/hr/domain/wellknown.go` y depende del árbol de Go: hay que revisarla en la separación framework/ERP (`docs/plan/SEPARACION-FW-ERP.md`);
  - los mutantes vivos de código anterior, uno por fila, con fichero, línea, tipo de mutante y herramienta (StrykerJS 10.1.1).

## 6. Reparto en tareas

| # | Tarea | Ficheros (propios) | Depende de | Modelo · esfuerzo | Por qué |
|---|---|---|---|---|---|
| T1 | Herencia de opciones (5.1) y sus pruebas | `src/config/inherit-options.ts` y `inherit-options.test.ts`, `src/config/normalize.ts`, y los ajustes de recuento de avisos en `src/config/*.test.ts` | — | Sonnet · alto | La lógica es corta y está especificada. El esfuerzo alto cubre el orden respecto a `editable` y `displayField` |
| T2 | Etiqueta de registro (5.2) y sus pruebas | `src/fields/record-label.ts` y `record-label.test.ts`, `src/fields/hooks.ts` y `src/fields/record-label-hook.test.tsx` (nuevo), `src/detail/form-model.ts` (sólo la reexportación), `Sheet.tsx`, `GridView.tsx`, `CommandPalette.tsx`, `SheetRelations.tsx` y sus pruebas `.tsx` | — | Sonnet · alto | Nueve funciones puras pequeñas, un gancho de dos líneas y cuatro sitios de llamada. El esfuerzo alto cubre las reglas de los ganchos y el `loading` de `useLookupLabel` |
| T3 | Demo: retención, MSW y Puestos (5.3-5.5) y sus pruebas | `demo/config/manifest.json`, `demo/mocks/entities.ts`, `demo/config/entities/position.config.json`, `demo/data/dataset.mjs`/`.d.mts`, `demo/mocks/catalog-i18n.ts`, `demo/config/i18n/{es,en,ar}.json`, `scripts/seed-karpo.mjs`, `scripts/demo-handlers.test.mjs`, `scripts/demo-dataset.test.mjs`, `src/config/demo-humo.test.ts` (nuevo), `e2e/ingles.e2e.ts` y, si hace falta, `e2e/organigrama.e2e.ts` | — | Sonnet · medio | Cambios mecánicos de datos y configuración, con el contenido exacto ya dado |
| T4 | Documentación (5.6, salvo `03-construccion.md`) | `docs/COMPATIBILIDAD-CONFIG.md`, `src/config/compat.ts` (fila `displayField`), `docs/PETICIONES-BACKEND.md` | T1, T2 | Sonnet · bajo | El texto está redactado; sólo hay que regenerar la tabla |
| T5 | e2e de Proveedores, StrykerJS, batería, cobertura y humo en vivo; memoria de trabajo y commit | `e2e/proveedores.e2e.ts` (nuevo), `package.json`, `package-lock.json`, `.gitignore`, `stryker.front-humo.config.mjs`, `vitest.stryker-humo.config.ts`, `docs/LICENCIAS.md` si `licencias --check` lo pide, `docs/trabajo/front-humo-config/03-construccion.md` | T1-T4 | El constructor (modelo de la sesión) · medio | Integra, mide, fija los rangos de mutación y decide si algo vuelve a T1-T3. No conviene delegarlo |

**Paralelo:** T1, T2 y T3 a la vez, porque sus ficheros no se solapan. T4 después de T1 y T2. T5 al final.

Sólo una cosa toca a dos tareas: los recuentos de avisos que suban por T1 en pruebas que no son de T3. Esos ajustes son de T1.

Es el plan más barato que cumple: dos módulos pequeños y puros, sin cambiar contratos, API pública ni dependencias de ejecución.

## 7. Pruebas

**Regla:** cada prueba nueva marcada *(falla hoy)* **se ejecuta primero sobre el código sin cambiar y debe fallar**. Se anota en `03-construccion.md` que falló, y después pasa. Los nombres siguen la convención del fichero.

### T1: `src/config/inherit-options.test.ts` (unit, node)

**Con la configuración real de la demo** (`loadDemoReport()` de `__fixtures__/demo-config.ts`):

- *(falla hoy)* `supplier`: el campo `category` del detalle es `kind: 'select'`, con 10 opciones cuyos `value` coinciden con los de `form` y cuyos `label.key` son `entities.supplier.options.category.<valor>`.
- *(falla hoy)* `supplier`: la columna `category` es `select`, con las mismas 10 opciones, y `editable === true`.
- *(falla hoy)* `asset`: la columna `class` y el detalle `class` son `select`, con las opciones de `form`. El detalle sigue con `editable === false`.
- En toda la demo, las únicas columnas y campos del detalle que heredan son exactamente `supplier.category` y `asset.class` (columna y detalle de cada uno). Así se fija el barrido.
- Los avisos de herencia del informe son **exactamente 4**, todos con `severity === 'info'`, y con la ruta y el mensaje exactos de 5.1. Esto mata el `StringLiteral` de `'info'` y el `BlockStatement` del bucle en `normalize.ts`.

**Casos sintéticos** (con `normalizeEntityConfig` y, donde sirva, con `inheritChoices` directamente):

- Negativos: un campo del detalle con `options` propias no se toca; un `lookup` no se toca; `checkbox` y `badge` no se tocan; un `text` sin homónimo cerrado sigue siendo `text`; un homónimo de `form` que es `lookup` no sirve de fuente; un homónimo `select` con `options` vacías no sirve de fuente.
- La columna hereda del detalle cuando `form` no tiene el campo, con `from: 'detail'` en el aviso.
- Copia profunda: mutar las `options` del detalle no cambia las de `form`.
- Si el `field` está repetido en `form`, gana el primero.
- `multiselect` se hereda como `multiselect`.
- `inheritMessage('category', 'select', 'form')` da el texto exacto.
- *(falla con la regla si no se captura antes la reserva)* Una entidad **sin `displayField`** con columnas `[badge status, text code (hereda select), text name]` conserva `displayField === 'code'`. Mata `===`→`!==`, `() => true`, `() => false` y `'text'`→`''` en la línea de `textFallback`.
- Una entidad **sin `displayField` y sin ninguna columna `text`** cae en `primaryKey` (y, sin él, en `'id'`). Mata el mutante del encadenamiento opcional (`?.` → `.`), que lanzaría una excepción.

### T2

**`src/fields/record-label.test.ts` (unit, node).** Tabla de casos por función. Cada caso empieza con `clearLookupCache()` y, si lo necesita, siembra la caché con `rememberLookupLabel`.

- `getIn`: rutas con punto, tramo ausente y tramo no objeto (los mismos casos de `form-model.test.ts:39-43`, que sigue pasando por la reexportación).
- `displayLookupOf`: encuentra en las columnas; si no, en el detalle; si no, en el formulario; cuando hay en varias, gana la columna. Devuelve `undefined` si el campo es `text`, si es `lookup` sin `lookup` definido, o si no existe.
- `displayValueOf`: clave literal con punto (`{'a.b': 1}`) frente a ruta (`{a: {b: 2}}`): gana la literal.
- `recordLabel`: sin lookup, `String` del valor (también números); `null`, `undefined` y `''` dan `undefined`; con lookup en caché, la etiqueta; con lookup fuera de la caché, `undefined` y **nunca** el UUID; con ruta con punto.
- `lookupArgsOf`: sin fila → `{ NO_LOOKUP, undefined }`; sin lookup y con fila → `{ NO_LOOKUP, undefined }` (el valor **no** se pasa); con lookup → `{ la definición, el valor }`.
- `recordLabelState`: sin fila → `{ undefined, false }`, aunque `state` diga otra cosa; con lookup → devuelve `state` tal cual (`{ 'X', false }` y `{ undefined, true }`); sin lookup → `{ recordLabel, false }`, aunque `state.loading` sea `true`.
- `titleOf`: con etiqueta → la etiqueta; sin etiqueta y cargando → el nombre de la entidad; sin etiqueta y sin cargar → `String(row.id)`.
- `rowLabelOf`: sin fila → `''`; con lookup en caché → la etiqueta; con lookup fuera de caché y `row.name` cadena → `row.name`; con lookup fuera de caché y `row.name` no cadena (número, ausente) → `''` y nunca el UUID; sin lookup → valor, y si falta `row.name`, y si falta `row.id`; sin lookup y todo nulo → `''`; sin lookup con valor `''` → `''` (como hoy).
- `recordLabelOr`: con etiqueta → la etiqueta; sin etiqueta → `fallback`; sin fila → `fallback`.
- `NO_LOOKUP` no tiene `lookup` y está congelado.

**`src/fields/record-label-hook.test.tsx` (components, jsdom)**, con `renderHook` y los proveedores `ApiContext` y `ManifestContext`, y `clearLookupCache()` en cada caso:

- Sin lookup y con valor en el `displayField`: `loading === false` en el primer pintado **y después de un `rerender`**, y la etiqueta es el valor. El API de prueba no recibe ninguna llamada.
- Con lookup y caché vacía: primero `{ undefined, true }`; después, la etiqueta del party. Hace **un solo** GET; un segundo `renderHook` con el mismo id no lanza otro (pasa por la caché).
- Con lookup y GET que falla: acaba en `{ undefined, false }`.
- Sin fila: `{ undefined, false }`.

**Componente `Sheet`** (el `.test.tsx` del detalle que ya existe, o uno nuevo):

- *(falla hoy)* Un proveedor con `supplier` = UUID y un API de prueba que devuelve el party con `name`: el título acaba siendo el nombre.
- Mientras el GET está pendiente, el título es el nombre de la entidad y no contiene el UUID.
- Si el GET falla, el título es `row.id`.
- Regresión: una entidad con `displayField` de texto sigue igual.

**Componente `GridView`:**

- *(falla hoy)* Con la caché llena, el nombre accesible de la fila del proveedor es el nombre del party.
- Sin caché, no es el UUID.

### T3

**`src/config/demo-humo.test.ts` (unit, node):**

- *(falla hoy)* `supplier.withholdingRate` es `kind: 'decimal'` con `format: '0.00'` en la columna, el formulario y el detalle, y tiene `min` 0 y `max` 50 en el formulario y el detalle.
- `getCodec('decimal').format('15.00', def, 'es') === '15,00'` y `format('0', def, 'es') === '0,00'`.
- *(falla hoy)* Puestos: la columna `status` es `badge` con 6 opciones, cuyos `value` son exactamente los identificadores de `WellKnownPositionStatuses`, en ese orden. El fichero se lee con:
  ```ts
  const ruta = fileURLToPath(new URL('../../../../contexts/hr/domain/wellknown.go', import.meta.url));
  expect(existsSync(ruta), 'falta contexts/hr/domain/wellknown.go: esta prueba depende del árbol de Go').toBe(true);
  ```
  y la prueba exige que la expresión regular extraiga **exactamente 6** identificadores antes de compararlos, para que un cambio de formato en Go falle con un mensaje claro y no con una lista vacía.
- El filtro `status` tiene las mismas opciones, y `views[0].badgeField === 'status'`.
- Las seis claves existen en es, en y ar.

**`scripts/demo-handlers.test.mjs`:**

- *(falla hoy)* `PUT` y `POST` de un proveedor con `withholdingRate: '60'` dan 422 `range`.
- *(falla hoy)* Con `'15.555'` dan 422 `range`.
- Con `'50'` y con `'7.5'` dan 2xx.
- Los catálogos `position-statuses` devuelven en `es` `['Activo','Inactivo','Vacante','Congelado','Pendiente de aprobación','Presupuestado']`, y en `en` los nombres de Go. Sustituye la aserción de `:549`.

**`scripts/demo-dataset.test.mjs`:**

- Todo puesto con titular es `Active` y tiene `vacant === false`.
- Hay exactamente dos puestos `Budgeted` y uno `Pending Approval`, sin titular y con `vacant === false`.

**`e2e/ingles.e2e.ts:300-303`:**

- El conjunto permitido pasa a {Active, Inactive, Vacant, Frozen, Pending approval, Budgeted}.
- Las palabras prohibidas pasan a {Activo, Inactivo, Vacante, Congelado, Pendiente de aprobación, Presupuestado}.
- Se mantiene «al menos dos estados distintos».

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
     - `npm install -D -E @stryker-mutator/core@10.1.1 @stryker-mutator/vitest-runner@10.1.1`, las mismas versiones que la rama de los mapas;
     - en `.gitignore`, `reports/` y `.stryker-tmp/`;
     - `npm run licencias -- --check`; si se queja, `npm run licencias` y se versiona `docs/LICENCIAS.md`.
   - **Rangos de líneas.** Después de escribir el código, el constructor fija los números de línea de: (a) las dos líneas nuevas de `normalize.ts` (captura de `textFallback` y bucle de avisos), y (b) el cuerpo de `useRecordLabel` en `src/fields/hooks.ts`. Los anota en `03-construccion.md`. StrykerJS admite `fichero:inicio-fin`.
   - **Configuración propia, con otro nombre**, para no chocar con el `stryker.config.mjs` de la rama de los mapas:
     - `stryker.front-humo.config.mjs`: `testRunner: 'vitest'`, `vitest.configFile: 'vitest.stryker-humo.config.ts'`, `coverageAnalysis: 'perTest'`, `reporters: ['clear-text','progress','html']`, `htmlReporter.fileName: 'reports/mutation/front-humo.html'`, `tempDirName: '.stryker-tmp'`, `concurrency: 4`, `timeoutFactor: 3`.
     - `mutate`, lista final:
       - `src/config/inherit-options.ts`
       - `src/fields/record-label.ts`
       - `src/config/normalize.ts:<inicio>-<fin>` (rango a)
       - `src/fields/hooks.ts:<inicio>-<fin>` (rango b)
     - `vitest.stryker-humo.config.ts`, con el plugin de React como `vitest.config.ts` y dos proyectos:
       - `unit` (`environment: 'node'`): `src/config/inherit-options.test.ts`, `src/config/demo-humo.test.ts` y `src/fields/record-label.test.ts`;
       - `components` (`environment: 'jsdom'`, `setupFiles: ['src/test/setup.ts']`): sólo `src/fields/record-label-hook.test.tsx`.
   - **Ejecución:** `npx stryker run stryker.front-humo.config.mjs`.
   - **Regla de alcance y criterio:**
     - «Código nuevo con decisiones» son `inherit-options.ts`, `record-label.ts` y los dos rangos de `normalize.ts` y `hooks.ts`. En todo ello: **cero supervivientes y cero NO COVERED**.
     - Los cambios en `Sheet.tsx`, `GridView.tsx`, `CommandPalette.tsx` y `SheetRelations.tsx` son una llamada sin ramas nuevas a una función ya mutada. No se mutan; los cubren sus pruebas de componente y `e2e/proveedores.e2e.ts`.
     - La línea de `displayField` de `normalize.ts` sólo cambia un identificador, que StrykerJS no muta. No entra en el rango; sus alternativas (`primaryKey`, `'id'`) son código anterior.
     - `demo/**` y `scripts/**` son datos y dobles de la demo, no dominio (§5 de `docs/FORMA-DE-TRABAJO.md`: «sobre el dominio tocado»). No se mutan. Esta exclusión, y la de los `.tsx`, es una lectura del planificador, y queda declarada y razonada aquí para el juez.
     - Un mutante equivalente se enumera en `03-construccion.md` con fichero, línea, tipo y la razón de la equivalencia. No se deja ninguno sin explicar.
     - Si sobrevive un mutante en código anterior del que el cambio no depende, va a «Para BACKLOG.md» con fichero, línea, tipo y herramienta.
     - Si StrykerJS no arranca, se anota «no ejecutada», nunca «aprobada».
5. **Humo en vivo** contra la instancia que ya corre en http://127.0.0.1:5173 (modo go; Vite recarga los cambios de esta misma carpeta):
   - **no** se para ni se relanza;
   - **no** se ejecuta `e2e/local.e2e.ts`, porque lanza su propio `karpo:local` y chocaría con la instancia;
   - se entra como `admin`, con la contraseña de `.karpo-local/credenciales.json`, que no se copia en ningún documento;
   - en Proveedores (cuadrícula y `/supplier/<id>?mode=edit`), Activos y Puestos se comprueba que la categoría sale en español, el selector, el título con el nombre y la retención «15,00»;
   - se guarda un cambio de categoría (la base es un SQLite temporal y desechable);
   - Puestos sólo mostrará «Activo», porque la base de esta instancia se sembró con el `seed-karpo.mjs` antiguo: es lo esperado. `Budgeted` y `Pending Approval` se ven en la demo y en la próxima siembra;
   - Instalaciones y Delimitaciones seguirán en inglés: es lo esperado (B-24);
   - las capturas se dejan en el directorio temporal de la sesión, no en el repositorio.
6. Por último, `git status` sólo muestra rutas de `front/react/` y `docs/trabajo/front-humo-config/`. Después va el commit único, `fix(front): …`, en español y con la línea de atribución, sin push.

## 8. Decisiones para Javier

Ninguna. Todas son técnicas y reversibles, y quedan anotadas en la memoria de trabajo:

- la herencia de opciones;
- la etiqueta de registro con funciones puras, sólo en las pantallas;
- dejar `labelOf` como está y anotarlo en B-7;
- la retención como `decimal`, con el MSW alineado con Go;
- los estados de Puestos en la demo;
- no corregir los nombres de sala;
- StrykerJS como dependencia de desarrollo, ya aprobado en §8;
- no mutar los `.tsx` ni la demo, con la razón declarada en §7 T5.4.

## 9. Consultas al asesor

Ninguna.
