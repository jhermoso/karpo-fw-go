# Análisis: front-humo-config (vuelta 2, con las respuestas del asesor)

Base: worktree `C:/Git/Paranoia/Karpo.Fw.Go/.claude/worktrees/humo-front`, rama `fix/front-react-humo`, sobre `origin/main` 0ab9cf2, sin cambios. Las rutas son relativas a `front/react/` salvo que se diga otra cosa. No he ejecutado la aplicación ni las pruebas. Todo lo que sigue está leído en el código o sale de un barrido con `node` sobre los JSON.

## 1. Situación de partida

### 1.0 Cómo llega la configuración (común a todos los fallos)

- `npm run karpo:local` levanta Vite en modo `go` con la misma configuración que la demo (`scripts/karpo-local.mjs:148,162,199-202`). El mismo `demo/config/manifest.json` sirve en los dos modos, y `go/…` se resuelve a `../angular/config/entities` (`vite.config.ts:22`). Lo que falla con Karpo Go real se reproduce en la demo con MSW.
- Orden de carga: `overlayPath` se funde con el `overlay` en línea (`src/config/manifest.ts:228-247`). Después se aplican los permisos y se llama a `normalizeEntityConfig(raw, overlay)`.
- La fusión es por identidad (`id`, `field`, `action`, `value`) (`src/config/merge.ts:10-58`). Las secciones de Proveedores se llaman `main` tanto en la configuración de Go como en los overlays, así que la fusión casa: no se duplica ninguna sección.

### 1.1 Fallo 1: «Categoría de gasto» sale como texto libre en la edición

**Causa, comprobada en la configuración.** `front/angular/config/entities/purchases/supplier.config.json` declara `category` de tres formas:
- en `form`, `type: select` con 10 `options`;
- en `detail.sections[main]`, `type: text`, `editable: true`, sin opciones;
- en `grid.columns`, `type: text` con `filterable: true`.

`demo/config/overlays/supplier.i18n.json:15-41` sólo da `labelKey` a las opciones de `form`.

**Mecanismo.** React edita en el detalle (`src/detail/Sheet.tsx`). El normalizador construye cada superficie por separado (`src/config/normalize.ts:470-480`, `kindOf` en `:395-410`). La herencia M-8 (`inheritFromForm`, `normalize.ts:1104-1135`) sólo copia `hint`, `placeholder`, `maxLength` y `help` (`INHERITED_PROPS`, `:1105`), no `type` ni `options`. Por eso el campo del detalle queda en `text`.

**Barrido de los otros select** (todas las `*.config.json` de `front/angular/config/entities` y `demo/config/entities`, buscando campos con opciones en `form` y sin ellas en el detalle o en la columna). Sólo salen dos casos:
- Proveedores `category`: detalle `text` editable y columna `text`.
- Activos `class` (`asset.config.json`): columna `text` (`:174`) y detalle `text` no editable (`:282`); el select con opciones está sólo en `form` (`:55`).

Los otros tres que cita el encargo tienen otra causa (ver 1.2):
- Instalaciones `type`: es un lookup, no un select. La columna muestra `typeName`.
- Puestos `status`: configuración propia de la demo.
- Delimitaciones: `typeName`.

**Karpo C# (Angular).** `detail-field-config.service.ts:58-90` (en `C:/Git/Paranoia/Karpo/010-Front/Angular/src/app/views/detalle/services/`) toma el tipo del campo del detalle o, si falta, de la columna, y las `options` sólo del detalle. Nunca mira `form`. Angular tiene el mismo hueco en el detalle, pero edita con `form` (`editType: direct`), así que allí no se nota. Que React herede del formulario es una extensión propia, con precedente en M-8.

### 1.2 Fallo 2: valores de enumeración crudos en las cuadrículas

| Pantalla | Campo | Causa comprobada |
|---|---|---|
| Proveedores | `category` | Columna `type: text` sin opciones (1.1) |
| Activos | `class` | Columna `type: text` sin opciones (1.1). Las claves de traducción existen: `entities.asset.options.class.*` en es/en |
| Instalaciones | `typeName` | Columna `text` (`facility.config.json:50`). Go manda el nombre del catálogo en el idioma de la base: «Room», «Building», «Floor» |
| Delimitaciones | `typeName` | Columna `text` (`demo/config/entities/boundary.config.json:29`). Mismo origen que Instalaciones |
| Puestos | `statusName` | La columna es `badge` con un `badgeMap` cuyas claves son los nombres en español de la demo (Cubierto, Abierto, Planificado, Cerrado: `demo/config/entities/position.config.json:32-41`). Go devuelve `statusName` = «Active», «Inactive», «Vacant», «Frozen», «Pending Approval» o «Budgeted» (`contexts/hr/domain/wellknown.go:12-17`), que no casa con ninguna clave |
| Productos (correcto) | `kind` | Funciona porque la columna repite el `badgeMap` (`product.config.json:67-75`) y el detalle repite las `options` (`:141-149`) |

Más hechos sobre Puestos:
- Los identificadores de estado en Go son constantes del dominio, `20000000-0000-0000-0001-00000000000{1..6}` (`contexts/hr/domain/catalogs.go:55-60`). El DTO devuelve `status` (el identificador) y `statusName` (`contexts/hr/application/positions.go:107-108,151`).
- Go deduce «Vacant» y no deja fijarlo (`catalogs.go`, comentario de `PositionStatus`; `position.go:95`).
- El filtro de la demo usa identificadores `10000000-0000-0000-0011-…` (`position.config.json:73-76`), que no existen en Go: con Go el filtro no devuelve nada.
- El conjunto de datos los genera con `wellKnown(11, n)` (`demo/data/dataset.mjs:727-732`) y usa dos de ellos (`:751`).
- Lo que depende de esos nombres:
  - `demo/mocks/catalog-i18n.ts:69-72` los traduce;
  - `e2e/ingles.e2e.ts:300-303` exige Filled, Open, Planned y Closed.

**Cómo se pintan los valores** (`src/fields/viewers.tsx:82-102`): `SelectViewer` pinta la etiqueta como texto y `BadgeViewer` una píldora con `option.tone`. Los dos caen en `String(value)` cuando el valor no está en las opciones: un valor desconocido sale crudo, nunca vacío.

**Petición ya abierta.** `docs/PETICIONES-BACKEND.md:38` (B-24) recoge exactamente lo de `typeName` y los catálogos, con dos salidas: respetar `Accept-Language` o devolver una clave estable. El MSW de la demo lo simula (`demo/mocks/catalog-i18n.ts`).

### 1.3 Fallo 3: la cabecera del detalle muestra un UUID

- En la configuración de Go, `displayField` es `supplier` (`supplier.config.json`). Es el UUID del party. El manifiesto lo convierte en lookup a `party` en la columna, el `form` y el `detail` (`manifest.json`, overlay de `supplier`).
- El título del detalle lee el valor tal cual: `String(getIn(row, config.displayField) ?? row.id)` (`src/detail/Sheet.tsx:466-470`).
- El mismo patrón está en cuatro sitios más:
  - `labelOf` (`src/api/hooks.ts:113-116`): la etiqueta de un lookup que apunte a esta entidad;
  - `rowLabel` (`src/grid/GridView.tsx:370-376`): el nombre accesible de la fila;
  - la pista de la paleta (`src/shell/CommandPalette.tsx:214`);
  - el árbol y «Dentro de» (`src/detail/SheetRelations.tsx:81,145`).
- La resolución de lookups ya existe: caché `src/fields/lookup-cache.ts` y `useLookupLabel` (`src/fields/hooks.ts:61-75`).
- Barrido del manifiesto: Proveedores es la **única** entidad cuyo `displayField` es un lookup. Ninguna configuración tiene `lookupEntity: "supplier"`.
- Go no devuelve nombre: `SupplierDTO` sólo lleva `supplier` (`contexts/purchases/application/suppliers.go:41`). B-7 (`PETICIONES-BACKEND.md:21`) pide etiquetas de las referencias en general.
- **Karpo C#** muestra lo mismo: `detail-header.service.ts:60-69` devuelve `recordData[displayField]` sin resolver nada.

### 1.4 Fallo 4: la retención sale sin formato local

- `withholdingRate` es `type: text` en las tres superficies de `supplier.config.json`, y el overlay del manifiesto no lo cambia.
- Go la envía como cadena decimal (`suppliers.go:43`) y la limita a 0-50 con dos decimales (`contexts/purchases/domain/supplier.go:68-69`). El MSW la valida de 0 a 100 (`demo/mocks/entities.ts:775`): la demo y Go no coinciden.
- Lo que cuentan los códecs (`src/fields/codecs.ts`):
  - `decimal` viaja como cadena canónica (`:3`);
  - `fractionDigitsOf` entiende `0.00`, `n2` y `decimals:2` (`:106-114`);
  - `percentage` no multiplica, sólo añade «%» (`:162`).
- El manifiesto ya cambia el `type` con un overlay en línea, por ejemplo en los lookups de `supplier`.
- Karpo C# trata `percentage` y `decimal` como numéricos en la cuadrícula (`grid-column-builder.service.ts:365-372`, filtro numérico). No he comprobado cómo los formatea.

### 1.5 Fuera del encargo, pero comprobado

- **Nombres de instalación «truncados».** `demo/data/dataset.mjs:335` compone el nombre de cada sala con las dos primeras palabras del edificio: `${label} (${name.split(' ')[0]} ${name.split(' ')[1] ?? ''})`, que da cosas como «… (Sede de)». `scripts/seed-karpo.mjs:202-213` lo manda tal cual a Go, que admite hasta 200 caracteres (`contexts/facilities/domain/facility.go:149`). No lo trunca Go: sale así del generador.
- **Árabe.** En `demo/config/i18n/ar*.json` faltan las claves `entities.supplier.options.category.*` y `entities.asset.options.class.*`. El juez de UX sólo exige es y en.
- **Trench:** no hay checkout local (`CLAUDE.md`, tabla de proyectos), así que no se ha podido leer.
- **Decisiones comunes:** ninguna regula cómo pinta el front las enumeraciones. Valen D-1 y D-127 (los esquemas de Go y C# son distintos y lo común es el contrato HTTP), y por eso las etiquetas se arreglan en la configuración del front o se piden al backend, no en el esquema.

## 2. Fuentes y patrones

| Patrón o fuente | Referencia | Por qué encaja aquí (o no) |
|---|---|---|
| **Capa anticorrupción** | Evans, *Domain-Driven Design* (2003), cap. 14 | El normalizador ya traduce la configuración de Angular y Go al modelo de React (`normalize.ts`, `compat.ts`). Completar ahí lo que el detalle y la columna no repiten es su función, y evita parchear entidad por entidad |
| **Datos de referencia en la cuadrícula** (clave → etiqueta; se filtra y se edita por clave y se muestra la etiqueta) | AG Grid, «Reference Data» (`refData`) | Es la regla que piden los fallos 1 y 2a: el valor viaja como clave (`fixed-asset`) y se pinta su etiqueta. Corresponde a la columna `select` con `options` |
| **Enumeración con etiqueta** | JSON Schema 2020-12, `oneOf` + `const` + `title`; react-jsonschema-form, «enumNames/oneOf» | Una sola definición de la lista de valores cerrados, con su etiqueta. Respalda tomar las opciones de una única fuente (`form`) en lugar de copiarlas en tres sitios |
| **Formato numérico local** | ECMA-402 `Intl.NumberFormat` y CLDR | Es lo que ya usa `formatDecimalString`. Basta con declarar el campo `decimal` para que es dé «15,00» |
| **Referencias expandidas** | OData v4 `$expand`; JSON:API «compound documents» (`include`) | La salida de fondo del fallo 3 está en el backend (`supplierName` o `?expand=labels`, B-7). No encaja como arreglo del front ahora, pero justifica la petición |
| **Claves estables para traducir catálogos** | W3C, «Internationalization Best Practices for Spec Developers» (separar identificador y texto visible) | Respalda B-24 (clave estable o `Accept-Language`) frente a un diccionario de nombres en el front |
| **WCAG 2.2** | 2.4.6 (encabezados y etiquetas), 4.1.2 (nombre, función, valor), 3.1.2 (idioma de las partes) | Un título o una fila que se anuncian como UUID incumplen 2.4.6 y 4.1.2 en la práctica. Los valores en inglés dentro de una pantalla en español tocan 3.1.2 |

## 3. Hechos, opiniones y lo no comprobado

### Hechos (secciones 1.0 a 1.5, con su ruta)

- Los fallos 1 y 2 de Proveedores y Activos nacen de que `form` es la única superficie con opciones.
- Puestos falla porque las claves de la demo y los nombres de Go no coinciden, y además los identificadores de la demo no existen en Go.
- Instalaciones y Delimitaciones fallan porque `typeName` llega en el idioma de la base (B-24).
- El fallo 3 nace de que `displayField` es un UUID y el título no lo resuelve. Angular tiene el mismo defecto.
- El fallo 4 nace de que el campo es `text`.
- `SelectViewer` y `BadgeViewer` caen en el valor crudo cuando no lo encuentran en las opciones.
- El códec `select` rechaza al validar un valor que no esté en las opciones (`codecs.ts:355-360`).
- Las categorías de Go (`contexts/purchases/domain/invoice.go:33-42`) y las clases (`contexts/assets/domain/asset.go:40-…`) coinciden con las opciones de `form`.

### Opiniones (con las respuestas del asesor)

1. **Fallos 1 y 2a.** Ampliar la herencia del normalizador con una regla estrecha:
   - sólo hereda un campo o columna de tipo normalizado `text`, sin `options` propias y sin `lookup`;
   - la fuente es el homónimo con opciones cerradas: para el detalle, `form`; para la columna, `form` y si no `detail`;
   - se copian `kind` y `options` con `structuredClone`, con aviso `info`;
   - debe ejecutarse antes de derivar `column.editable` (`normalize.ts:1343-1363`).

   Con la regla «sólo `text`», `blocked` (checkbox o badge) queda fuera. No hace falta heredar badgeMap de la columna al detalle ni los lookups.
2. **Tipo de lo heredado.** La columna pasa a `select`, no a `badge`: las opciones de `form` no traen tono, y diez píldoras neutras son ruido. El detalle editable de `category` pasa a selector (el arreglo). Efecto derivado: la celda de la cuadrícula se edita en línea con selector, porque `:1362` sólo excluye `badge`. Hoy se puede teclear una categoría inválida.
3. **Fallo 2b** (`typeName` de Instalaciones y Delimitaciones). Sólo una petición al backend: se añade a B-24 la evidencia del humo del 2026-11-28 y no se traduce en el front.
4. **Fallo 2c** (Puestos). Alinear la demo con Go: seis estados con sus identificadores literales; `badgeMap` y filtro sobre `status` (el identificador, no `statusName`); claves nuevas en es, en y ar. Ajustar también `catalog-i18n.ts` y `e2e/ingles.e2e.ts`. No contradice el punto 3: el estado de un puesto es un ciclo de vida con comportamiento en el dominio, no un catálogo de clasificación.
5. **Fallo 3.** Una función única que dé la etiqueta del registro: si el `displayField` es un lookup, resolverlo con la caché.
   - Obligatoria en `Sheet.tsx`, en `labelOf` (con un solo nivel encadenado, para evitar ciclos) y en `rowLabel` (accesibilidad).
   - Con la misma función, sin pruebas propias: la paleta y `SheetRelations`.
   - Mientras carga no se enseña el UUID.
   - A la vez, pedir `supplierName` en el DTO, enlazado con B-7.
6. **Fallo 4.** `"type": "decimal", "format": "0.00"` en las tres superficies de `withholdingRate`, mediante el overlay en línea del manifiesto. No `percentage`: la etiqueta ya dice «(%)». Anotar o corregir que el MSW valida de 0 a 100 y Go de 0 a 50.
7. **Fuera de la tarea.** El nombre de las salas en `dataset.mjs:335` se puede corregir si es trivial, pero cambia el conjunto de datos y puede tocar `scripts/demo-dataset.test.mjs`, las pruebas e2e y las capturas: mejor anotarlo.

### Riesgos

- `displayField` tiene una reserva: `columns.find(c => c.kind === 'text')` (`normalize.ts:1370-1374`). Si la herencia convierte la primera columna `text` de una entidad sin `displayField` explícito, el título de esa entidad cambia. Hoy no afecta a Proveedores ni a Activos, que declaran `displayField`, pero conviene una prueba.
- Con la columna `select`, un valor que Go mande y no esté en las opciones se ve crudo, pero no pasa la validación al editar (`codecs.ts:355-360`). Hoy las listas coinciden con Go.

### No comprobado

- Cómo se comporta el filtro de columna (`filterable: true`) cuando la columna pasa de `text` a `select`.
- Si `test:e2e` tiene casos que lean «fixed-asset», «0.00» o el UUID tal cual, y se rompan.
- Si la cabecera del detalle o `document.title` usan el título en otros sitios aparte de los citados.
- Si el catálogo de tipos de instalación se puede ampliar por API (con eso, un diccionario en el front sería aún peor idea).
- Cómo formatea Angular los decimales y si edita Proveedores con el formulario modal. Lo deduzco de `editType: direct` y `editTitle`, no lo he visto funcionar.
- Lo que hace Trench: no hay checkout local.
- Si los fallos se ven igual en la instancia que corre en http://127.0.0.1:5173. No he abierto el navegador; todo sale del código.

## 4. Consultas al asesor

Ninguna pendiente. Las seis de la vuelta anterior están contestadas e incorporadas arriba.
