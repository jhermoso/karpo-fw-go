# Plan: b2-front-mapas (parte del front de B-2 y B-26)

Carpeta: `C:/Git/Paranoia/Karpo.Fw.Go/.claude/worktrees/brave-elion-03b5d4`. Rama: `feat/front-react-mapas-pmtiles`. Hoy la rama está en `0ab9cf2`, que es igual a `origin/main`, así que la línea base de la rama es la de `origin/main`.

Este plan sustituye al anterior. Incorpora la respuesta del asesor: los supervivientes y la cobertura anteriores a la tarea van a `BACKLOG.md` §2g.

**Excepción de alcance: `BACKLOG.md` §2g, exigida por FORMA-DE-TRABAJO §5.** Se añade una sola viñeta nueva al final de §2g y no se tocan las que ya hay. Fuera de esa viñeta, sólo se tocan `front/react/` y `docs/trabajo/b2-front-mapas/`. El backend no se cambia. Esta línea va también en la PR.

## 0. Resumen

**Cinco piezas:**
1. **El front enlaza por `code`.** `boundaryCode()` devuelve `code` y nada más; desaparece el respaldo NUTS (hallazgo 1).
2. **Las migas que se abren desde la URL piden el padre a la API.** Un índice `code → {parentCode, name}` por nivel, construido con `GET /api/geography/boundaries?level=`. Desaparece `parentCandidates` (hallazgo 3).
3. **La demo entera pasa a la escalera ISO/INE:** datos, GeoJSON, `karpo-demo.pmtiles`, MSW, manifiesto, sembrador, pruebas, e2e y capturas (hallazgo 2).
4. **El PMTiles real:**
   - `karpo:local --pmtiles <fichero>` arranca Go con `KARPO_PMTILES` y el front lee `/geo/karpo.pmtiles` a través del proxy;
   - una prueba opcional comprueba el fichero real;
   - el mapa enseña la atribución que trae la tesela, obligatoria por la CC BY 4.0 del IGN (Q-8).
5. **StrykerJS entra como dependencia de desarrollo** (FORMA §8: «la primera tarea de front que mida la mutación»). Mide `aggregate.ts`, `nav.ts`, `sources.ts` y `attribution.ts`.

**Fuera de esta rama:**
- `shortName` real (B-24);
- Navarra `ES-NC` (tarea aparte del backend);
- OSM (D-a);
- islas con municipios en la demo (ver §4.5, decisión T-2);
- leer la geometría de un nivel de teselas sin abrirlo (`loadFeaturesOf` sigue devolviendo `null` con `pmtiles`; §1, consecuencia 3).

## 1. Contextos delimitados afectados

| Contexto o capa | Cambio |
|---|---|
| **Geografía (consumida, no cambia)** | El front pasa a leer `code`, `parentCode` y `active` de `GET /api/geography/boundaries` y de `/{id}`, que ya existen desde la PR 126. Lee también el fichero estático público `/geo/karpo.pmtiles` (`KARPO_PMTILES`). No se pide nada nuevo para construir. Las peticiones B-19 y B-23 se actualizan (§4.8) |
| `front/react/src/map` | `aggregate.ts`, `nav.ts`, `sources.ts`, `use-map-level.ts`, `engine.ts`, `MapCanvas.tsx`, `MapView.tsx`, `i18n.ts` y `geo.ts` (sólo un comentario). Hay un fichero nuevo: `attribution.ts` |
| `front/react/src/api` | `normalizers.ts`: `Boundary` gana `code?` y `parentCode?` |
| Demo (`front/react/demo`, `scripts`) | `spain.mjs`, `dataset.mjs` y `dataset.d.mts`, `gen-geo.mjs`, `build-pmtiles.mjs`, `manifest.json`, `seed-karpo.mjs`, `karpo-local.mjs` y `capturas.mjs`. También los ficheros regenerados de `demo/public/geo` |
| Pruebas | Las unitarias de `src/map` y `src/api`, `scripts/*.test.mjs` y `e2e/*`. Hay una nueva y opcional: `src/map/pmtiles-real.test.ts`. El lector MVT pasa a `src/test/mvt.ts` |
| Herramientas | `@stryker-mutator/core` y `@stryker-mutator/vitest-runner` 10.1.1 (Apache-2.0). Se añaden `stryker.config.mjs`, `vitest.stryker.config.ts` y el script `mutacion` |
| Documentación | En el front: `README.md`, `docs/PETICIONES-BACKEND.md` y `docs/CONSULTAS-JAVIER.md`. Fuera del front: `BACKLOG.md` §2g (la excepción) y `docs/trabajo/b2-front-mapas/` |
| Resto de contextos y backend | No cambian |

**Consecuencias en tres niveles:**

1. **Contexto.**
   - La geografía es la única dueña de las claves: el front deja de fabricarlas con `nutsCode`, `lauCode` o `geoCode`.
   - Si el backend corrige Navarra (`ES-NA` a `ES-NC`), el front no cambia: el código y la tesela regenerada casan solos. Sólo cambiarían la demo (si se quiere imitar) y las URL guardadas con `code=ES-NA`, que pasarían a enseñar «sin datos» (§4.3, caso de código desconocido).
   - Las provincias 07, 35 y 38 y el NUTS 1 no tienen `code`. No son colocables y la cadena de agregación las salta.
2. **Artefactos.**
   - `boundaryCode` se exporta en `src/map/index.ts` y su semántica cambia: ahora sólo `code`. El paquete es privado (0.1.0) y no tiene consumidores fuera del repositorio. Theros no lo usa, porque genera configuración y no consume la biblioteca. Se avisa en la PR.
   - Entrar por la URL cuesta como mucho tres consultas de listado más que antes (niveles `3`, `2` y `country`), con caché para toda la sesión. Requiere `Geography.Boundary.Read`, el mismo permiso que ya exige la agregación (`loadChains`).
   - El manifiesto de la demo gana la fuente `karpo-pmtiles`, que no usa ningún nivel salvo en `karpo:local --pmtiles`.
3. **Despliegue y uso.**
   - Quien despliegue declara `{"type":"pmtiles","url":"/geo/karpo.pmtiles","layer":"boundaries"}` y arranca Go con `KARPO_PMTILES`. Sin la variable, la ruta da 404 y el mapa enseña su estado de «sin geometría».
   - Con teselas, las migas que se abren desde la URL llevan nombre (de la API), pero no caja. Al volver a una miga, el encuadre se hace con las entidades que pinta el lienzo, como hoy al abrir un nivel de teselas.
   - La atribución sale del propio fichero. Al regenerarlo con otra fecha del IGN, el pie cambia sin tocar la configuración.

## 2. Artefactos y patrones de obligado cumplimiento

El front no tiene `pkg/domain` ni `pkg/application`. Sus equivalentes son el contrato de lectura de la API y los patrones del propio front. No hay desviaciones.

- **CQRS (lado de lectura).** El front sólo usa consultas: `GET /api/geography/boundaries` (lista por `level`, paginada, con un tamaño máximo de 1000 = `domain.MaxPageSize` = `MAX_PAGE_SIZE`), `GET /api/geography/boundaries/{id}` y el fichero estático. No hay comandos, ni transacción, ni idempotencia que aplicar.
- **Permisos.** `Geography.Boundary.Read`. Ante un 403 o un error, la búsqueda devuelve `null` y la miga lleva el código como nombre. Es la degradación que ya existe hoy cuando no se encuentra el padre.
- **El adaptador `EntityApiExt` es la única vía al backend.** Nada de `fetch` directo a la API. Lo único que se pide fuera de la API es geometría (GeoJSON o PMTiles) del propio origen. Nada sale a terceros en tiempo de ejecución.
- **Contratos de configuración (`src/contracts/config.ts`).** `MapSourceDef` y `MapLevelDef` no cambian, así que `docs/COMPATIBILIDAD-CONFIG.md` tampoco.
- **La lógica va en módulos puros**, probados en el proyecto `unit` y medidos con StrykerJS: `aggregate.ts`, `nav.ts`, `sources.ts` y `attribution.ts`. Los hooks y componentes sólo cablean.
- **Caché con TanStack Query:**
  - `['map','codes',boundaryLevel]` con `staleTime: Infinity`;
  - `['map','geo',url]` y `['map','trail',…]` como hoy.
- **i18n.** Una clave nueva, `attribution`, en es y en (`src/map/i18n.ts`). El texto de la atribución se escribe tal como viene en la tesela, porque es un texto legal.
- **Demo.** Es determinista y versionada. `geo:build --check` y `tiles:build --check` deben quedar en verde. El fichero real no se versiona ni se descarga.

## 3. Librerías y herramientas

| Necesidad | Candidatas | Coste y complejidad | Funcionalidad | Licencia | Elegida |
|---|---|---|---|---|---|
| Leer PMTiles en el navegador y su atribución | `pmtiles` 4.5.0 (ya está) con `new Protocol({ metadata: true })` / leer la metadata a mano con `new PMTiles(url).getMetadata()` / la atribución en el manifiesto | Ninguna dependencia nueva. `metadata: true` añade la lectura de la sección de metadatos, que es pequeña, una vez por fichero | El TileJSON que el protocolo entrega a MapLibre lleva `attribution` (confirmado en `node_modules/pmtiles/dist/esm/index.js`: `attribution:r.attribution`). MapLibre la guarda en la fuente. Leerla a mano duplica la cabecera. Ponerla en el manifiesto se desincroniza al regenerar | BSD-3-Clause | **`Protocol({ metadata: true })`** y leer `source.attribution` |
| Pintar | `maplibre-gl` 6.19.0 (ya está) | — | `querySourceFeatures`, filtros y `maxzoom` de la fuente (ya fijado a 8 en `use-map-level.ts:92`) | BSD-3-Clause | La misma |
| Mostrar la atribución | El control `AttributionControl` de MapLibre / la línea propia `data-kx-part="notice"` que ya usa el aviso de geometría esquemática | El control trae su propio CSS, que habría que pasar por temas, RTL y AAA | La línea propia ya está maquetada, traducida y probada | — | **La línea propia** |
| Padre de un código al entrar por URL | (a) listado de la API por nivel / (b) un índice generado por el backend junto al `.pmtiles` / (c) `querySourceFeatures` de la tesela / (d) una tabla fija en el front | (a) 1-3 consultas con caché y nada nuevo en el backend. (b) Exige cambiar el backend, que esta tarea no toca. (c) Depende de lo que haya en la vista: si la cámara no está encima, no hay teselas. (d) Datos de España incrustados, y además 155 municipios insulares | (a) Sirve igual con GeoJSON y con teselas, y en la demo (MSW) | — | **(a)**. B-19 (buscar por código) lo abarataría y se actualiza como petición |
| Mutación | StrykerJS 10.1.1 (`@stryker-mutator/core` + `@stryker-mutator/vitest-runner`; la dependencia de pares es `vitest >=2`, compatible con vitest 5.1.2) / no medir / mutación a mano | Sólo para desarrollo: no entra en el paquete ni en el presupuesto de tamaño. Unos minutos por ejecución sobre 4 ficheros | La exige §5. Es la herramienta que fija §8 | Apache-2.0 (comprobado con `npm view`) | **StrykerJS 10.1.1** |

- No entra ninguna dependencia de ejecución nueva.
- Las dos de desarrollo pasan por `npm run licencias -- --check`. Si alguna transitiva no está en la lista permitida, el constructor para e informa: no se fuerza la lista.
- El lockfile se versiona.

## 4. Diseño detallado

### 4.1 Claves: `src/map/aggregate.ts` y `src/api/normalizers.ts`

```ts
// aggregate.ts
export interface BoundaryLike {
  id?: string;
  level?: string | number;
  /** Clave pública del mapa que da la API (ISO 3166-1/2, INE; la isla, NUTS 3). */
  code?: string;
}
/** Clave con la que la delimitación se une a la geometría: `code` de la API, sin respaldo. */
export function boundaryCode(boundary: BoundaryLike): string { return str(boundary.code); }
```

- `isLocatable`, `chainOf`, `aggregateRows`, `keyOf` y `levelValues` no cambian.
- Se quitan los campos `geoCode`, `nutsCode`, `lauCode`, `ineCode` y `abbreviation` de `BoundaryLike`, y se reescribe el comentario de cabecera.
- `normalizers.ts`: en `Boundary` se añaden `code?: string;` y `parentCode?: string;`. Se conservan `nutsCode` y el resto, porque la API los sigue enviando y la rejilla de delimitaciones los enseña.
- `geo.ts:11`: el comentario pasa a «ISO alfa-2 (países), ISO 3166-2 (comunidades), INE (provincias y municipios), NUTS 3 (islas)».

### 4.2 `src/map/nav.ts`

- Se borran `parentCandidates` y su prueba. No estaba exportada en `src/map/index.ts`.
- El comentario de cabecera pasa a `?view=map&level=region&code=ES-MD&layout=list`, y el de `geojsonUrlFor`, a `region-ES-MD`.
- `levelStem` no cambia: `${level.id}-${code}` da `region-ES-MD` y `city-28`.

### 4.3 Migas desde la URL: `src/map/sources.ts`

```ts
/** Lo que la API sabe de una clave del mapa en un nivel. */
export interface CodeEntry { code: string; parentCode: string | null; name: string }

/**
 * Índice `code → CodeEntry` de un nivel de la API (`level` = `boundaryLevel`), recorriendo todas las páginas
 * de `GET /api/geography/boundaries?level=`. Sólo entran las activas con `code` (la clave es única entre
 * las activas); para en `total` o en `LIST_ALL_LIMIT` filas.
 */
export async function loadCodeIndex(
  api: Pick<EntityApiExt, 'boundaries'>, level: string, signal?: AbortSignal,
): Promise<Map<string, CodeEntry>>;
```

- `loadCodeIndex` pide `{ level, page, size: MAX_PAGE_SIZE }`, con las páginas desde 1, mientras `vistas < total`, la página traiga filas y `vistas < LIST_ALL_LIMIT`.
- Una fila entra si `str(code) !== ''` y `active !== false`. `parentCode: str(parentCode) || null` y `name: name || code`.

```ts
export interface TrailArgs {
  nav: MapNav;
  rootName: string;
  /** Entidades que se ven en el nivel `index` al abrir `parentCode`; `null` si no hay geometría (o son teselas). */
  load(index: number, parentCode: string | null): Promise<GeoFeature[] | null>;
  /** La clave `code` del nivel `index` según la API; `null` si no se conoce o no se pudo leer. */
  lookup(index: number, code: string): Promise<CodeEntry | null>;
  skipSingle?: boolean;
}
```

**Algoritmo de `resolveTrail`.** Sustituye al bucle de `parentCandidates`. El resultado conserva su forma: `[raíz, ...cadena]`.

```
chain = []; index = nav.index; code = nav.code; skipped = false
mientras index > 0 y code !== null:
  d = index - 1
  si d === 0:
    siblings = await load(0, null); found = siblings?.find(code)
    entry = found ? null : await lookup(0, code)            // nombre del país con teselas
    parent = null
  si no:
    entry = await lookup(d, code)
    parent = entry?.parentCode ?? null
    siblings = parent !== null ? await load(d, parent) : null
    found = siblings?.find(code)
  chain.unshift({ index, code, name: found?.name ?? entry?.name ?? code,
                  bbox: found?.bbox (si hay), skipped: skipped (si es true) })
  si d > 0 y parent === null: parar        // clave desconocida o API sin permiso
  skipped = skipSingle && !!found?.hasChildren && siblings?.length === 1
  index = d; code = parent
```

- **Con GeoJSON (la demo):**
  - `28` → `lookup` da `ES-MD` → `load(region, 'ES-MD')` encuentra 28 con su caja;
  - `ES-MD` → `ES` → `load(country, 'ES')`;
  - `ES` → `load(0, null)`.
- **Con teselas:** `load` devuelve `null`, así que los nombres salen de la API y las migas van sin caja.
- **Una isla** (`ES532`, nivel 3) → `ES-IB`. Un municipio insular (`07040`) sólo aparecería como `nav.code` en una vista con un nivel por debajo de `local`, que no existe. Su padre (`ES532`) lo prueba `loadCodeIndex` (§6).

**`src/map/use-map-level.ts`:**

```ts
export const TILE_MAXZOOM = 8; // = maxzoom de la tesela real (docs/GEOGRAFIA.md); lo comprueba pmtiles-real.test
```

- Sustituye al literal `maxzoom: 8`.
- `useCrumbs` obtiene `api = useEntityApiExt()` y pasa `lookup: (index, code) => lookupCode(client, api, view, index, code)`.
- Se añade la clave `rootName` a la consulta de las migas, como hoy.

```ts
async function lookupCode(client: QueryClient, api: EntityApiExt, view: MapViewDef, index: number, code: string): Promise<CodeEntry | null> {
  const level = view.levels[index]!.boundaryLevel;
  try {
    const codes = await client.fetchQuery({ queryKey: ['map', 'codes', level], staleTime: Infinity,
      queryFn: ({ signal }) => loadCodeIndex(api, level, signal) });
    return codes.get(code) ?? null;
  } catch { return null; }
}
```

- `loadFeaturesOf` no cambia: con `pmtiles` sigue devolviendo `null`.
  - **Qué consecuencia tiene, y por qué se acepta:** con teselas, `resolveEntry` y las migas no pueden saltar niveles sin abrirlos. Es la limitación que ya está documentada en `useEntryResolver` y en `skippableFeature`.
  - **Qué queda resuelto:** las migas por URL tienen nombre y cadena completa con el `.pmtiles` real.
  - **Lo que no** (cajas y salto de niveles únicos con teselas) se anota en la viñeta de §2g.

### 4.4 Atribución: `engine.ts`, `attribution.ts`, `MapCanvas.tsx` y `MapView.tsx`

- `engine.ts`: `new pmtiles.Protocol({ metadata: true })`.
- `src/map/attribution.ts`, nuevo y puro:

```ts
/** Texto de atribución de una fuente de MapLibre (`source.attribution`), sin etiquetas HTML y recortado; '' si no hay. */
export function sourceAttribution(source: unknown): string;
```

  - Quita `<…>` con `/<[^>]*>/g`, une los espacios y recorta.
  - Si no es un objeto o no trae una cadena, devuelve `''`.
  - React escribe el resultado como texto, nunca como HTML.

- `MapCanvas.tsx`: la prop nueva es `onAttribution?(text: string): void`.
  - En el mismo efecto de teselas (`collect`, en `idle`), tras `getSource(SOURCE_ID)`, se llama `latest.current.onAttribution?.(sourceAttribution(map.getSource(SOURCE_ID)))` sólo si el texto cambia. La comparación se guarda en una ref, como `reportedFeatures`.
- `MapView.tsx`:
  - estado `attribution` (string);
  - si la fuente no es esquemática y `attribution !== ''`, se pinta `<p data-kx-part="notice" role="note">{t('attribution', { text: attribution })}</p>` en el mismo sitio que el aviso esquemático (los dos no coinciden nunca).
- `i18n.ts`: `attribution` es «Datos: {{text}}» en es y «Data: {{text}}» en en.
- **Con GeoJSON no hay atribución:** no hay fuentes GeoJSON reales, y se anota.

### 4.5 La demo pasa a la escalera ISO/INE

**`demo/data/spain.mjs`** (datos escritos a mano; los códigos de `go run ./cmd/geokeys`, sólo lectura):

- **`SPAIN_REGIONS`** (sustituye a `SPAIN_NUTS2`): `{ code, nuts, name, nuts1, cell }`, con `code` en ISO 3166-2 y `nuts` el NUTS 2 de antes. La tabla de paso es exactamente la de `keys.csv`:

| NUTS 2 | ISO | NUTS 2 | ISO | NUTS 2 | ISO | NUTS 2 | ISO |
|---|---|---|---|---|---|---|---|
| ES11 | ES-GA | ES23 | ES-RI | ES43 | ES-EX | ES61 | ES-AN |
| ES12 | ES-AS | ES24 | ES-AR | ES51 | ES-CT | ES62 | ES-MC |
| ES13 | ES-CB | ES30 | ES-MD | ES52 | ES-VC | ES63 | ES-CE |
| ES21 | ES-PV | ES41 | ES-CL | ES53 | ES-IB | ES64 | ES-ML |
| ES22 | **ES-NA** (el defecto conocido, como el backend) | ES42 | ES-CM | | | ES70 | ES-CN |

- **`SPAIN_LEVEL3`** (sustituye a `SPAIN_NUTS3`): `{ code, nuts, name, region, kind, ine? }`.
  - Provincia: `code` es su INE de 2 cifras (el `ine` de hoy) y `kind: 'province'`.
  - Isla: `code` es su NUTS 3 (`ES532`) y `kind: 'island'`.
  - `region` es el ISO de la comunidad.
  - El recuento no cambia: 59, que son 49 provincias y 10 islas.
- **`MUNICIPALITIES`** pasa a estar indexado por el código de la provincia: `'28'` y `'08'`.
- **`SHORT_NAMES`** pasa a estar indexado por el código nuevo (`'ES-MD': 'Madrid'`…).
- **`SPAIN_NUTS1`** no cambia: es un dato y no entra en el mapa.
- **Decisión T-2: no se añaden municipios insulares ni las provincias 07, 35 y 38 sin nivel.**
  - Por qué: añadir filas a la demo desplaza los UUID deterministas de todo lo que se genera después (instalaciones, festivos, capturas), y el camino insular ya lo cubren las pruebas unitarias (§6).
  - Las islas siguen colgando de su comunidad, como en la tesela, cuyo `parentCode` también se salta la provincia.

**`demo/data/dataset.mjs` y `dataset.d.mts`:**
- Cada delimitación de la escalera gana `code` y `parentCode`, igual que la API:
  - país: `code` = alfa-2, sin `parentCode`;
  - NUTS 1: ninguno de los dos;
  - comunidad: ISO, con padre `'ES'`;
  - provincia o isla: su `code`, con padre el ISO de su comunidad;
  - municipio: `code` = INE, con padre el código de su provincia.
- `nutsCode`, `ineCode` y `lauCode` se conservan como datos.
- `byNuts` pasa a `byCode`, y `municipalities[].nuts3` pasa a `province`. `buildFacilities` compara `muni.province === '28'`.
- **No cambia el orden de creación de los UUID.**

**`demo/mocks/handlers/geography.ts`:** sin cambios de lógica, porque `view()` copia la fila. Se reescribe el comentario de cabecera, que dice «escalera NUTS».

**`scripts/gen-geo.mjs`:**
- Escribe `country-ES.geojson`, `region-<ISO>.geojson` (19 ficheros) y `city-28.geojson` / `city-08.geojson`.
- Propiedades:
  - `code`, `name` y `shortName` (sólo en la demo);
  - `level` y `kind` (`country`, `region`, `province`, `island` o `municipality`);
  - `parentCode`: vacío en los países, como hoy;
  - `hasChildren`;
  - `lauCode` en los municipios.
- Desaparecen `alpha2`, `alpha3`, `nutsCode` e `ineCode`: el front no los lee, comprobado con grep.
- `index.json`: `fileStem` pasa a `"world | <nivel>-<código del padre>: country-ES, region-ES-MD, city-28"`.
- Los ficheros antiguos (`region-ES11` … `region-ES70`, `city-ES300` y `city-ES511`) se borran con `git rm`.
- El total sigue siendo de 24 ficheros.

**`scripts/build-pmtiles.mjs`:**
- `PROPERTY_KEYS = ['code', 'name', 'shortName', 'level', 'kind', 'parentCode', 'hasChildren', 'lauCode']`.
- Se regenera `karpo-demo.pmtiles` y se comprueba con `--check`.
- `LEVEL_ZOOMS` y `MAX_ZOOM` no cambian.

**`demo/config/manifest.json`:**
- Los `defaultCode` pasan a `[null, 'ES', 'ES-MD', '28']`.
- En `map.sources` se añade `"karpo-pmtiles": { "type": "pmtiles", "url": "/geo/karpo.pmtiles", "layer": "boundaries" }`. No es esquemática y ningún nivel la usa por defecto.

**`scripts/seed-karpo.mjs`:**
- `goByNuts` pasa a `goByCode`, rellenado con `b.code` de `level=2&country=ES` y `level=3&country=ES`.
- `resolveBoundary` usa `b.code` para los niveles 2 y 3. País y municipio no cambian.
- El mensaje de «sin resolver» muestra `code`.

**`scripts/karpo-local.mjs`, opción `--pmtiles <fichero>`:**
- Comprueba que el fichero existe; si no, falla nombrándolo.
- Pasa `KARPO_PMTILES` (ruta absoluta) en el `env` de `karpo serve`.
- Arranca Vite con `KARPO_MAP_SOURCE=karpo-pmtiles`.
- `VITE_CONFIG_SOURCE` cambia en dos cosas:
  - `PROXIED` añade `'/geo/karpo.pmtiles'` si está `KARPO_MAP_SOURCE`;
  - un plugin de Vite (`configureServer` y `configurePreviewServer`), activo sólo con esa variable, responde a `GET /config/manifest.json` con el manifiesto del disco, con el `source` de cada nivel de cada vista `map` sustituido por `karpo-pmtiles`.
- La sustitución es una función pura exportada, `withMapSource(manifest, sourceId)`, con prueba en `scripts/karpo-local.test.mjs`.
- `--smoke` con `--pmtiles` comprueba además `GET /geo/karpo.pmtiles` con `Range: bytes=0-126`, en directo y por el proxy: `206`, `Accept-Ranges: bytes` y 127 bytes que empiezan por `PMTiles` y el byte `3`.

**Capturas y e2e.**
- En `scripts/capturas.mjs`:
  - `mapa-region` pasa a `code=ES-CT`, con el texto «Provincias de Cataluña…»;
  - `mapa-ciudad` pasa a `code=28`.
- En `e2e/mapa.e2e.ts`, `e2e/rtl.e2e.ts`, `e2e/rtl-ar.e2e.ts`, `e2e/utilidades.e2e.ts` y `e2e/lib/pantallas.ts`: `ES30` pasa a `ES-MD`, `ES300` a `28`, `ES51` a `ES-CT` y `ES511` a `08`.
- Se regenera con `npm run capturas`. Sólo se versionan las tres de `VERSIONED`, y `mapa-pais-oscuro.png` se sustituye sólo si cambia.

**Criterio de limpieza (grep de aceptación):**

```
grep -rnE "\bES(30|300|51|511)\b" src scripts demo e2e --exclude-dir=dist
```

Sólo puede salir la columna `nuts` de `spain.mjs`. `nutsCode` sólo puede quedar en:
- `normalizers.ts`;
- `dataset.mjs` y `dataset.d.mts` (como dato);
- `demo/config/entities/boundary.config.json` y los i18n (la columna NUTS de la rejilla);
- el filtro `q` del MSW.

Los documentos históricos (`docs/PLAN*.md`, `docs/analisis`, `docs/notas`) no se reescriben.

### 4.6 Prueba opcional del fichero real: `src/map/pmtiles-real.test.ts`

- Está en el proyecto `unit` y usa `describe.skipIf(!process.env.KARPO_PMTILES)`.
- Lee el fichero con la clase `PMTiles` y una `Source` sobre `fs` (lectura por rangos, sin cargar 16 MB si no hace falta).
- El lector MVT de `pmtiles-file.test.ts` se mueve a `src/test/mvt.ts`, que no cuenta para la cobertura. Se amplía a los valores `bool`, `int`, `uint`, `sint`, `float` y `double` (campos 2 a 7).
- **Qué comprueba:**
  1. Cabecera v3, MVT, `minZoom 0` y `maxZoom === TILE_MAXZOOM`.
  2. `vector_layers` contiene `boundaries` y `labels`.
  3. `getTileJson('pmtiles://x').attribution` contiene `ign.es`, y `sourceAttribution` de ese objeto da el mismo texto sin etiquetas.
  4. En la tesela 0/0/0, capa `boundaries`:
     - cada entidad tiene `code` y un `level` de `{country, 2, 3, local}`;
     - las que no son país tienen `parentCode`;
     - están `ES`, `ES-MD` y `28`;
     - ningún `code` casa con `^ES\d{1,2}$` (ni NUTS 1 ni NUTS 2);
     - no están `07`, `35` ni `38`;
     - `ES-MD` tiene un `hasChildren` que `truthy` acepta.
  5. En la tesela 0/0/0, capa `labels`: `28079` con `parentCode` `28`, y `07040` con `parentCode` `ES532`.
- La pasa el constructor con `KARPO_PMTILES=C:/Git/Paranoia/geo-downloads/out/karpo.pmtiles`. Es un fichero fuera del repositorio, sólo de lectura, de 16,7 MB y del 2026-11-28. En la batería se salta.

### 4.7 StrykerJS

- `npm i -D -E @stryker-mutator/core@10.1.1 @stryker-mutator/vitest-runner@10.1.1`.
- `stryker.config.mjs`:
  - `testRunner: 'vitest'`;
  - `vitest: { configFile: 'vitest.stryker.config.ts' }`;
  - `mutate: ['src/map/aggregate.ts', 'src/map/nav.ts', 'src/map/sources.ts', 'src/map/attribution.ts']`;
  - `coverageAnalysis: 'perTest'`;
  - `reporters: ['clear-text', 'progress', 'html']`, con el HTML en `reports/mutation/index.html`;
  - `tempDirName: '.stryker-tmp'`, `concurrency: 4`, `timeoutFactor: 3`.
  - Los nombres de las opciones se confirman con la documentación del paquete instalado (`node_modules/@stryker-mutator/core`) antes de ejecutar.
- `vitest.stryker.config.ts`: el proyecto `unit` sólo con `src/map/**/*.test.ts`, entorno `node`, sin `pmtiles-real.test.ts` ni `pmtiles-file.test.ts`, que es lento y no prueba esos ficheros.
- `package.json`: `"mutacion": "stryker run"`. No entra en `check`, porque es lenta.
- `.gitignore`: se añaden `reports/` y `.stryker-tmp/`. `eslint.config.js` los ignora.
- **Comando del front para §8:** `cd front/react && npm run mutacion`. Va en el README y en la viñeta de `BACKLOG.md`. Que se añada a FORMA-DE-TRABAJO §8 se pide en la PR al orquestador, porque está fuera del alcance.

### 4.8 Documentación

**`front/react/docs/PETICIONES-BACKEND.md`:**
- **B-2: Hecha** (PR 126, `3c97010`, y esta rama), con el formato de B-1 (texto antiguo tachado). Dice:
  - `code` y `parentCode` en la API;
  - la tesela con `code` ISO o INE;
  - islas con NUTS 3 (excepción provisional D-c);
  - Navarra sale `ES-NA` (defecto conocido; lo corrige la semilla en una tarea aparte);
  - el NUTS 1 y las provincias 07, 35 y 38 quedan fuera de la escalera.
- **B-26: Hecha salvo `shortName`**, que pasa a B-24 (con enlace). Dice: `/geo/karpo.pmtiles` con `KARPO_PMTILES`, Range, ETag, z0-8, capas `boundaries` y `labels`, y la atribución en la metadata.
- **B-19:** la columna «Hoy en el front» añade que las migas por URL listan un nivel entero por `level` (hasta 3 consultas). La propuesta añade un filtro por `code` (`?code=28`). Se anota que el `q` del MSW también busca por código y el de Go no.
- **B-23:** «que cada antecesor lleve `level` y `code`», en vez de los códigos NUTS.
- No hace falta ninguna petición nueva para construir.

**`front/react/docs/CONSULTAS-JAVIER.md`:**
- Q-8 en la tabla: «Decidida (2026-11-27); el front ya está construido (2026-11-28). Natural Earth + IGN; OSM aplazado (D-a)».
- En su apartado se añade una línea con lo construido y el enlace a `docs/GEOGRAFIA.md`.

**`front/react/README.md`:**
- «Origen de los mapas» y «Geodatos»: `region-ES-MD`, `city-28`, las propiedades reales (`code`, `name`, `level`, `kind`, `parentCode`, `hasChildren` y `lauCode`; en la demo además `shortName`).
- Para un despliegue: el `.pmtiles` lo genera `tools/geo/build.sh`, lo sirve Go con `KARPO_PMTILES` en `/geo/karpo.pmtiles`, se declara con `layer: "boundaries"`, el zoom va de 0 a 8 y la atribución se muestra sola.
- `npm run karpo:local -- --pmtiles <fichero>` y `npm run mutacion`.
- Se quita `nutsCode` de la lista de propiedades.

**`BACKLOG.md` §2g, una sola viñeta nueva al final:** «Front (`front/react`): supervivientes de mutación y cobertura anteriores a la rama». Contiene:
- StrykerJS 10.1.1, `npm run mutacion` y la fecha;
- totales de muertos, vivos y sin cubrir;
- cada mutante vivo o sin cubrir de código anterior del que el cambio no depende, con `fichero:línea:columna` y su mutador;
- cada fichero de `src/map` tocado que esté por debajo del 80 %, con la cifra de la línea base y la de la rama;
- las dos limitaciones con teselas: migas por URL sin caja y sin salto de niveles únicos, y atribución sólo en fuentes `pmtiles`;
- que la viñeta anterior de las migas por URL queda resuelta en esta rama, y que el orquestador decide si la retira.

**`docs/trabajo/b2-front-mapas/`:**
- `02-plan.md` es este plan.
- `consultas.md` lleva la consulta sobre dónde anotar los supervivientes y la respuesta del asesor. Si el arnés no la ha escrito, la escribe el constructor.
- `03-construccion.md` lo escribe el constructor.

## 5. Tareas

| # | Tarea | Depende de | En paralelo con | Modelo y esfuerzo | Por qué |
|---|---|---|---|---|---|
| T0 | **Línea base.** Instalar StrykerJS (§4.7) con su configuración y el lockfile, y pasar `licencias --check`. Antes de tocar código, medir la cobertura de `src/map` (`npm run coverage`, por fichero) y la mutación de `aggregate.ts`, `nav.ts` y `sources.ts`, y guardar las cifras y la lista de supervivientes con su línea en `03-construccion.md` | — | — | Sonnet, esfuerzo bajo | Mecánica. Fija qué supervivientes son «anteriores» antes de que el diff los mezcle |
| T1 | **Núcleo del mapa:** §4.1 a §4.4 (`aggregate`, `normalizers`, `nav`, `sources` con `loadCodeIndex` y `resolveTrail`, `use-map-level` con `lookupCode` y `TILE_MAXZOOM`, `attribution.ts`, `engine`, `MapCanvas`, `MapView` e `i18n`), con `aggregate.test`, `nav.test`, `sources.test` y la prueba nueva de `attribution` | T0 | T2 | Sonnet, esfuerzo medio | El algoritmo de las migas y el cableado de TanStack Query son delicados, pero están definidos línea a línea |
| T2 | **Demo:** §4.5 salvo `karpo-local` (datos, `gen-geo` y su regeneración, `build-pmtiles` y su regeneración, manifiesto, sembrador). Pruebas de fixtures: `MapView.test`, `geo.test`, `style.test`, `labels.test`, `pmtiles-file.test` (con el lector movido a `src/test/mvt.ts`), `entity-api.test` y `scripts/demo-*.test.mjs`. Grep de aceptación | T0. `MapView.test` en verde después de T1 | T1 | Sonnet, esfuerzo medio | Es amplia y mecánica, pero toca datos generados y deterministas que deben cuadrar con los `--check` |
| T3 | **PMTiles real:** `karpo-local --pmtiles` con `withMapSource` y su prueba, y `pmtiles-real.test.ts` ejecutada con el fichero real. Una vuelta a mano: `npm run karpo:local -- --pmtiles …`, abrir `/facility?view=map&level=city&code=28` y comprobar migas «Mundo › España › Comunidad de Madrid › Madrid» y la atribución | T1, T2 | T4 | Sonnet, esfuerzo medio | Procesos (Go y Vite), proxy y lectura binaria. Un fallo aquí sólo se ve con el fichero real |
| T4 | **e2e y capturas:** rutas de §4.5, `npm run test:e2e` y `npm run capturas` | T1, T2 | T3 | Sonnet, esfuerzo bajo | Cambia URL. Las capturas se regeneran con el script |
| T5 | **Cierre:** `npm run check`, `npm run coverage` (80 % en lo tocado), `npm run mutacion` y matar los supervivientes de código nuevo o tocado con pruebas. Documentación de §4.8, la viñeta de `BACKLOG.md` §2g, `03-construccion.md` y un solo commit, sin push | T3, T4 | — | Sonnet, esfuerzo medio | Integración. Matar mutantes exige leer las pruebas |

- No hace falta Opus: el diseño fija firmas, algoritmo, datos y criterios.
- T1 y T2 trabajan sobre ficheros disjuntos. T2 es dueña de `MapView.test.tsx`.
- Si `licencias --check` falla en T0, o StrykerJS no arranca con vitest 5, se para:
  - la mutación figura como «no ejecutada»;
  - el constructor informa al orquestador;
  - no se sustituye por otra herramienta sin pasar por el asesor.

## 6. Pruebas

**`aggregate.test.ts`:**
- `boundaryCode` devuelve `code`.
- Una delimitación con `nutsCode`, `lauCode` y `geoCode` pero sin `code` da `''`.
- **El NUTS 1 de la API** (`level: '1'`, `nutsCode: 'ES5'`, sin `code`) no es colocable.
- Un municipio con `lauCode` y sin `code` no es colocable. Es el caso negativo del respaldo que se quita.
- `chainOf` de `07040` con antecesores [Mallorca (`3`, `ES532`), provincia 07 (sin nivel ni `code`), Illes Balears (`2`, `ES-IB`), Este (`1`, sin `code`), España (`country`, `ES`)] da `(local,07040)`, `(3,ES532)`, `(2,ES-IB)` y `(country,ES)`.
- `aggregateRows` suma una fila de 28079 en `28`, `ES-MD` y `ES`.

**`sources.test.ts`:**
- **`loadCodeIndex`** con una API falsa de dos páginas (`total` 3, `size` forzado):
  - recorre las dos;
  - `28` → `ES-MD`;
  - `ES532` → `ES-IB`;
  - `07040` → `ES532`;
  - `ES` → `parentCode null`;
  - excluye una fila sin `code` (NUTS 1);
  - excluye una inactiva con el mismo `code` que una activa: gana la activa;
  - para si una página viene vacía aunque `total` diga más.
- **`resolveTrail`:**
  - **GeoJSON:** `city`/`28` da raíz, España, Comunidad de Madrid y Madrid, cada miga con su caja. Las llamadas a `load` son exactamente `(2,'ES-MD')`, `(1,'ES')` y `(0,null)`.
  - **Teselas** (`load` siempre `null`): los mismos nombres, salidos de `lookup`, y ninguna caja.
  - **Isla:** `city`/`ES532` → `ES-IB` → `ES`.
  - **Código desconocido** (`lookup` → `null`): `[raíz, {code:'99', name:'99'}]` y ninguna llamada a `load`.
  - **API sin permiso** (`lookup` lanza y `lookupCode` devuelve `null`): igual que el caso anterior. Se prueba con `lookupCode` a través de un `QueryClient` real.
  - **`skipSingle`** se conserva: se adapta la prueba de hoy a `ES-MD` y `28`.
  - **País en el nivel de arriba con teselas:** `lookup(0,'ES')` se usa para el nombre sólo si la geometría no lo tiene. Con GeoJSON no se llama.

**`nav.test.ts`:** se quitan las pruebas de `parentCandidates`. `geojsonUrlFor` da `region-ES-MD` y `city-28`.

**`attribution.test.ts`:**
- quita etiquetas (`<a href="…">© IGN</a>` → `© IGN`);
- `undefined`, un número o un objeto sin `attribution` → `''`.

**`MapView.test.tsx`:**
- entrar por `?view=map&level=city&code=28` enseña las migas completas, con el nombre de la comunidad pedido a la API (MSW);
- con una fuente `pmtiles` falsa que informa una atribución, el pie la muestra;
- con una fuente esquemática, el pie no la muestra;
- el resto de casos con los códigos nuevos (ES51 pasa a ES-CT, ES511 a 08).

**`scripts/demo-config.test.mjs`:**
- los `defaultCode` son `[null,'ES','ES-MD','28']`;
- `karpo-pmtiles` existe, no es esquemática y ningún nivel la usa.

**`scripts/demo-geo.test.mjs` y `pmtiles-file.test.ts`:**
- 24 ficheros, `region-ES-MD` y `city-28`;
- cada entidad lleva `kind`, y ninguna `nutsCode` ni `alpha2`;
- los códigos de comunidad casan con `^ES-[A-Z]{2}$`; los de provincia, con `^\d{2}$` salvo las 10 islas `^ES[57]\d{2}$`; los de municipio, con `^\d{5}$`;
- todo `parentCode` existe como `code` del nivel de arriba;
- `--check` en verde.

**`scripts/demo-dataset.test.mjs`:**
- cada delimitación de la escalera tiene `code`;
- el NUTS 1 no tiene `code`;
- `parentCode` coherente con `parent`;
- los UUID de las instalaciones no cambian respecto a la línea base (se compara con un valor fijado en T0).

**`scripts/karpo-local.test.mjs`:** `withMapSource` cambia el `source` de todos los niveles de las vistas `map` y no toca nada más.

**`pmtiles-real.test.ts`:** §4.6, opcional.

**e2e:** `npm run test:e2e` en verde con las rutas nuevas. `e2e/mapa.e2e.ts` ya cubre la entrada por URL en ciudad y región, y ahora pasa por la API.

**Batería del front:** `npm run check`, `npm run test:e2e` y `npm run capturas`.

**Batería del repositorio:** como sólo se toca el front y la documentación, basta con que ningún enlace relativo de los `.md` tocados apunte a un fichero que no existe. `go build ./... && go vet ./... && go test -count=1 ./...` se ejecuta una vez en T5 como comprobación de que no se ha tocado nada fuera.

**Cobertura:** `npm run coverage`, mínimo del 80 % de líneas por fichero tocado de `src/map` y en `src/api/normalizers.ts`. Si un fichero ya estaba por debajo en T0, basta con que lo nuevo esté cubierto y la cifra no baje, y va a la viñeta de §2g.

**Mutación (exigida):**
- `npm run mutacion` sobre los cuatro ficheros de §4.7.
- Los mutantes de código nuevo o tocado se matan con pruebas; tampoco quedan «sin cubrir».
- Los de código anterior del que el cambio no depende se listan en la viñeta de §2g con fichero, línea:columna, mutador, herramienta, versión y fecha.

## 7. Decisiones para Javier

Ninguna. Todas las de este plan son técnicas y reversibles, y quedan anotadas:
- migas por la API;
- atribución leída de la tesela;
- demo sin municipios insulares (T-2);
- StrykerJS, que ya prevé §8.

Las de producto ya están tomadas en la parte de backend: D-a (sin OSM), D-b (z0 con todos los municipios) y D-c (islas con NUTS 3).

## 8. Consultas al asesor

Ninguna pendiente. La de esta vuelta (dónde se anotan los supervivientes y la cobertura anteriores) está contestada: en `BACKLOG.md` §2g, como excepción de alcance declarada. Va a `consultas.md`.

**Comando para Javier, al cerrar:**

```
cd C:/Git/Paranoia/Karpo.Fw.Go/.claude/worktrees/brave-elion-03b5d4/front/react && npm run karpo:local -- --pmtiles C:/Git/Paranoia/geo-downloads/out/karpo.pmtiles
```

Después se abre `http://localhost:5173/facility?view=map&level=city&code=28`. Debería verse:
- los municipios reales de Madrid;
- las migas «Mundo › España › Comunidad de Madrid › Madrid»;
- al pie, «Datos: Natural Earth (dominio público); Obra derivada de BDDAE … CC-BY 4.0 ign.es».
