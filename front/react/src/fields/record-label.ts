// Etiqueta de un registro (título de la ficha, nombre accesible de la fila, paleta, relaciones). Si el
// `displayField` es un lookup (Proveedores: el id del party), se muestra su etiqueta resuelta con la caché
// de lookups, nunca el UUID. Funciones puras: el gancho `useRecordLabel` (hooks.ts) sólo las encadena.
import type { EntityConfig, FieldDef, Row } from '../contracts';
import { cachedLookupLabel } from './lookup-cache';

/** Estructuralmente igual a `LookupLabelState` de hooks.ts (aquí no se importa: sería un ciclo). */
export interface LabelState {
  label: string | undefined;
  loading: boolean;
}

/** Definición sin lookup (constante de módulo, congelada): con ella useLookupLabel no hace nada. */
export const NO_LOOKUP: FieldDef = Object.freeze({
  field: '',
  label: Object.freeze({ literal: '' }),
  kind: 'text',
  required: false,
  editable: false,
});

/** Lee una ruta con punto ('location.country'). */
export function getIn(source: unknown, path: string): unknown {
  let current: unknown = source;
  for (const part of path.split('.')) {
    if (typeof current !== 'object' || current === null) return undefined;
    current = (current as Record<string, unknown>)[part];
  }
  return current;
}

/**
 * Definición lookup del displayField: la primera con field === displayField, kind === 'lookup' y lookup
 * definido, buscando en este orden: columnas, secciones del detalle, secciones del formulario. Si no, undefined.
 */
export function displayLookupOf(config: EntityConfig): FieldDef | undefined {
  const sections = [...config.detail.sections, ...(config.form?.sections ?? [])];
  const candidates: FieldDef[] = [...config.columns, ...sections.flatMap((s) => s.fields)];
  return candidates.find((def) => def.field === config.displayField && def.kind === 'lookup' && def.lookup !== undefined);
}

/** Valor crudo del displayField: la clave literal si existe en la fila; si no, getIn (igual que readField). */
export function displayValueOf(row: Row, config: EntityConfig): unknown {
  return config.displayField in row ? row[config.displayField] : getIn(row, config.displayField);
}

/**
 * Etiqueta síncrona, sin red. Sin lookup: String(valor), o undefined si es null, undefined o ''.
 * Con lookup: cachedLookupLabel(lookup, valor), o undefined si no está en la caché. Nunca el UUID.
 */
export function recordLabel(row: Row, config: EntityConfig): string | undefined {
  const value = displayValueOf(row, config);
  const def = displayLookupOf(config);
  if (def) return cachedLookupLabel(def.lookup!, value);
  return value === null || value === undefined || value === '' ? undefined : String(value);
}

/**
 * Argumentos para useLookupLabel: { def: lookup, value } si el displayField es lookup y hay fila; si no,
 * { def: NO_LOOKUP, value: undefined } (sin valor, `loading` de useLookupLabel es false).
 */
export function lookupArgsOf(row: Row | undefined, config: EntityConfig): { def: FieldDef; value: unknown } {
  const def = row ? displayLookupOf(config) : undefined;
  return def ? { def, value: displayValueOf(row!, config) } : { def: NO_LOOKUP, value: undefined };
}

/**
 * Estado final: sin fila → { undefined, false }; displayField lookup → `state` tal cual;
 * si no → { label: recordLabel(row, config), loading: false }.
 */
export function recordLabelState(row: Row | undefined, config: EntityConfig, state: LabelState): LabelState {
  if (!row) return { label: undefined, loading: false };
  if (displayLookupOf(config)) return state;
  return { label: recordLabel(row, config), loading: false };
}

/** Título de la ficha en lectura y edición: state.label ?? (state.loading ? entityName : String(row.id)). */
export function titleOf(row: Row, entityName: string, state: LabelState): string {
  return state.label ?? (state.loading ? entityName : String(row.id));
}

/**
 * Nombre accesible de la fila. Sin fila → ''. Si el displayField es lookup: recordLabel(row, config) y,
 * si no está en caché, row.name si es cadena y si no ''. Si no es lookup, igual que antes:
 * v = displayValueOf(row, config) ?? row.name ?? row.id; v nulo → '', si no String(v).
 */
export function rowLabelOf(row: Row | undefined, config: EntityConfig): string {
  if (!row) return '';
  if (displayLookupOf(config)) return recordLabel(row, config) ?? (typeof row.name === 'string' ? row.name : '');
  const value = displayValueOf(row, config) ?? row.name ?? row.id;
  return value === null || value === undefined ? '' : String(value);
}

/** recordLabel(row, config) ?? fallback; sin fila, fallback. Para la paleta y las relaciones. */
export function recordLabelOr(row: Row | undefined, config: EntityConfig, fallback: string): string {
  return (row ? recordLabel(row, config) : undefined) ?? fallback;
}
