// Herencia de opciones (docs/COMPATIBILIDAD-CONFIG.md, «Herencia de pistas»): las configuraciones de Go
// declaran la lista cerrada de un campo (`select` con `options`) sólo en `form`; el detalle y la columna
// del mismo campo llegan como `text`, y se veía el valor crudo («fixed-asset») en vez de su etiqueta.
// Lo resuelve la capa anticorrupción: el normalizador copia `kind` y `options` del homónimo cerrado.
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
export function isClosedChoice(def: FieldDefExt): boolean {
  return (def.kind === 'select' || def.kind === 'multiselect') && (def.options?.length ?? 0) > 0 && !def.lookup;
}

/** ¿Puede heredar? kind === 'text', sin options (o vacías), sin lookup. */
export function canInheritChoice(def: FieldDefExt): boolean {
  return def.kind === 'text' && (def.options?.length ?? 0) === 0 && !def.lookup;
}

/** Construye el mensaje del aviso (la usa inheritChoices; se exporta para probarla). */
export function inheritMessage(field: string, kind: 'select' | 'multiselect', from: 'form' | 'detail'): string {
  return `el campo \`${field}\` hereda el tipo \`${kind}\` y sus opciones de \`${from}\``;
}

/** El primer campo de cada `field`, si es una fuente cerrada (si se repite, gana el primero, como M-8). */
function closedByField(sections: SectionDefExt[] | undefined): Map<string, FieldDefExt> {
  const first = new Map<string, FieldDefExt>();
  for (const section of sections ?? []) {
    for (const field of section.fields) if (!first.has(field.field)) first.set(field.field, field);
  }
  return new Map([...first].filter(([, field]) => isClosedChoice(field)));
}

/** Copia `kind` y `options` de `source` en `target` y devuelve el `kind` copiado. */
function copyChoice(target: FieldDefExt, source: FieldDefExt): 'select' | 'multiselect' {
  const kind = source.kind as 'select' | 'multiselect';
  target.kind = kind;
  target.options = structuredClone(source.options);
  return kind;
}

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
): InheritedOptions[] {
  const inherited: InheritedOptions[] = [];
  const fromForm = closedByField(form);
  detail.forEach((section, i) => {
    section.fields.forEach((field, j) => {
      const source = fromForm.get(field.field);
      if (!source || !canInheritChoice(field)) return;
      const kind = copyChoice(field, source);
      inherited.push({
        field: field.field,
        path: `detail.sections[${i}].fields[${j}]`,
        message: inheritMessage(field.field, kind, 'form'),
        from: 'form',
        kind,
      });
    });
  });
  const fromDetail = closedByField(detail);
  columns.forEach((column, k) => {
    if (!canInheritChoice(column)) return;
    const formSource = fromForm.get(column.field);
    const from = formSource ? 'form' : 'detail';
    const source = formSource ?? fromDetail.get(column.field);
    if (!source) return;
    const kind = copyChoice(column, source);
    inherited.push({ field: column.field, path: `grid.columns[${k}]`, message: inheritMessage(column.field, kind, from), from, kind });
  });
  return inherited;
}
