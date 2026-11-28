import { beforeEach, describe, expect, it } from 'vitest';
import type { EntityConfig, FieldDef, LookupDef, Row } from '../contracts';
import { clearLookupCache, rememberLookupLabel } from './lookup-cache';
import {
  NO_LOOKUP,
  displayLookupOf,
  displayValueOf,
  getIn,
  lookupArgsOf,
  recordLabel,
  recordLabelOr,
  recordLabelState,
  rowLabelOf,
  titleOf,
} from './record-label';

const PARTY: LookupDef = { entity: 'party', valueField: 'id', displayField: 'name' };
const OTHER: LookupDef = { entity: 'company', valueField: 'id', displayField: 'name' };
const UUID = '0192a000-0000-7000-9000-0000000000aa';

function def(field: string, over: Partial<FieldDef> = {}): FieldDef {
  return { field, label: { literal: field }, kind: 'text', required: false, editable: true, ...over };
}

function section(fields: FieldDef[]) {
  return { id: 's', title: { literal: 's' }, columns: 1, collapsible: false, collapsed: false, fields };
}

function config(displayField: string, parts: { columns?: FieldDef[]; detail?: FieldDef[]; form?: FieldDef[] } = {}): EntityConfig {
  return {
    id: 'e',
    name: { literal: 'E' },
    namePlural: { literal: 'Es' },
    endpoint: '/e',
    apiVersioned: true,
    primaryKey: 'id',
    displayField,
    editable: true,
    saveMode: 'form',
    presentation: 'panel',
    dataSource: { pagination: 'server', listStyle: 'maintenance', baseFilter: {} },
    columns: (parts.columns ?? []).map((c) => ({ ...c, sortable: false })),
    filters: [],
    form: parts.form ? { sections: [section(parts.form)], create: true, edit: true } : null,
    detail: { sections: parts.detail ? [section(parts.detail)] : [], childGrids: [] },
    views: [{ kind: 'grid' }],
    defaultView: 'grid',
    commands: [],
    help: [],
    warnings: [],
  };
}

const lookupDef = (lookup: LookupDef = PARTY) => def('supplier', { kind: 'lookup', lookup });
const SUPPLIER = config('supplier', { columns: [lookupDef()] });
const TEXT = config('name', { columns: [def('name')] });

beforeEach(() => clearLookupCache());

describe('getIn', () => {
  it('lee rutas con punto, y da undefined con un tramo ausente o no objeto', () => {
    const value = { a: { b: { c: 3 } }, n: 1, z: null };
    expect(getIn(value, 'a.b.c')).toBe(3);
    expect(getIn(value, 'n')).toBe(1);
    expect(getIn(value, 'a.x.c')).toBeUndefined();
    expect(getIn(value, 'n.x')).toBeUndefined();
    expect(getIn(value, 'z.x')).toBeUndefined();
    expect(getIn(null, 'a')).toBeUndefined();
  });
});

describe('displayLookupOf', () => {
  it('busca en columnas, después en el detalle y después en el formulario; gana la columna', () => {
    const col = lookupDef(PARTY);
    const det = lookupDef(OTHER);
    const frm = def('supplier', { kind: 'lookup', lookup: { ...PARTY, entity: 'form' } });
    expect(displayLookupOf(config('supplier', { columns: [def('x'), col], detail: [det], form: [frm] }))?.lookup).toBe(PARTY);
    expect(displayLookupOf(config('supplier', { detail: [def('x'), det], form: [frm] }))).toBe(det);
    expect(displayLookupOf(config('supplier', { form: [def('x'), frm] }))).toBe(frm);
  });

  it('da undefined si el campo es text, si es lookup sin lookup o si no existe', () => {
    expect(displayLookupOf(config('supplier', { columns: [def('supplier')] }))).toBeUndefined();
    expect(displayLookupOf(config('supplier', { columns: [def('supplier', { kind: 'lookup' })] }))).toBeUndefined();
    expect(displayLookupOf(config('supplier', { columns: [def('supplier', { kind: 'select', lookup: PARTY })] }))).toBeUndefined();
    expect(displayLookupOf(config('supplier', { columns: [lookupDef()].map((d) => ({ ...d, field: 'otro' })) }))).toBeUndefined();
    expect(displayLookupOf(config('supplier'))).toBeUndefined();
  });
});

describe('displayValueOf', () => {
  it('gana la clave literal con punto sobre la ruta; si no está, la ruta', () => {
    const cfg = config('a.b');
    expect(displayValueOf({ id: '1', 'a.b': 1, a: { b: 2 } } as Row, cfg)).toBe(1);
    expect(displayValueOf({ id: '1', a: { b: 2 } } as Row, cfg)).toBe(2);
    expect(displayValueOf({ id: '1', 'a.b': undefined, a: { b: 2 } } as Row, cfg)).toBeUndefined();
  });
});

describe('recordLabel', () => {
  it('sin lookup: String del valor; null, undefined y vacío dan undefined', () => {
    expect(recordLabel({ id: '1', name: 'Sede' } as Row, TEXT)).toBe('Sede');
    expect(recordLabel({ id: '1', name: 7 } as Row, TEXT)).toBe('7');
    expect(recordLabel({ id: '1', name: 0 } as Row, TEXT)).toBe('0');
    expect(recordLabel({ id: '1', name: null } as Row, TEXT)).toBeUndefined();
    expect(recordLabel({ id: '1' } as Row, TEXT)).toBeUndefined();
    expect(recordLabel({ id: '1', name: '' } as Row, TEXT)).toBeUndefined();
    expect(recordLabel({ id: '1', loc: { name: 'Madrid' } } as Row, config('loc.name'))).toBe('Madrid');
  });

  it('con lookup: la etiqueta de la caché; fuera de la caché, undefined y nunca el UUID', () => {
    const row = { id: '1', supplier: UUID } as Row;
    expect(recordLabel(row, SUPPLIER)).toBeUndefined();
    rememberLookupLabel(OTHER, UUID, 'Otra');
    expect(recordLabel(row, SUPPLIER)).toBeUndefined();
    rememberLookupLabel(PARTY, UUID, 'Acme');
    expect(recordLabel(row, SUPPLIER)).toBe('Acme');
    const nested = config('p.id', { columns: [def('p.id', { kind: 'lookup', lookup: PARTY })] });
    expect(recordLabel({ id: '2', p: { id: UUID } } as Row, nested)).toBe('Acme');
  });
});

describe('lookupArgsOf', () => {
  it('sin fila o sin lookup da NO_LOOKUP y ningún valor; con lookup, la definición y el valor', () => {
    expect(lookupArgsOf(undefined, SUPPLIER)).toEqual({ def: NO_LOOKUP, value: undefined });
    const none = lookupArgsOf({ id: '1', name: 'Sede' } as Row, TEXT);
    expect(none.def).toBe(NO_LOOKUP);
    expect(none.value).toBeUndefined();
    const args = lookupArgsOf({ id: '1', supplier: UUID } as Row, SUPPLIER);
    expect(args.def).toBe(SUPPLIER.columns[0]);
    expect(args.value).toBe(UUID);
  });
});

describe('recordLabelState', () => {
  it('sin fila: sin etiqueta y sin cargar, diga lo que diga el estado', () => {
    expect(recordLabelState(undefined, SUPPLIER, { label: 'X', loading: true })).toEqual({ label: undefined, loading: false });
  });

  it('con lookup devuelve el estado tal cual', () => {
    const row = { id: '1', supplier: UUID } as Row;
    const done = { label: 'X', loading: false };
    const busy = { label: undefined, loading: true };
    expect(recordLabelState(row, SUPPLIER, done)).toBe(done);
    expect(recordLabelState(row, SUPPLIER, busy)).toBe(busy);
  });

  it('sin lookup: la etiqueta del valor y sin cargar, aunque el estado diga que carga', () => {
    expect(recordLabelState({ id: '1', name: 'Sede' } as Row, TEXT, { label: 'otra', loading: true })).toEqual({ label: 'Sede', loading: false });
  });
});

describe('titleOf', () => {
  const row = { id: 'r-1' } as Row;
  it('la etiqueta; sin ella y cargando, el nombre de la entidad; si no, el id', () => {
    expect(titleOf(row, 'Proveedor', { label: 'Acme', loading: true })).toBe('Acme');
    expect(titleOf(row, 'Proveedor', { label: undefined, loading: true })).toBe('Proveedor');
    expect(titleOf(row, 'Proveedor', { label: undefined, loading: false })).toBe('r-1');
    expect(titleOf({ id: 5 } as unknown as Row, 'P', { label: undefined, loading: false })).toBe('5');
  });
});

describe('rowLabelOf', () => {
  it('sin fila da vacío', () => {
    expect(rowLabelOf(undefined, SUPPLIER)).toBe('');
    expect(rowLabelOf(undefined, TEXT)).toBe('');
  });

  it('con lookup: la caché; fuera de ella, row.name si es cadena; si no, vacío y nunca el UUID', () => {
    expect(rowLabelOf({ id: UUID, supplier: UUID, name: 'Nombre' } as Row, SUPPLIER)).toBe('Nombre');
    expect(rowLabelOf({ id: UUID, supplier: UUID, name: 3 } as Row, SUPPLIER)).toBe('');
    expect(rowLabelOf({ id: UUID, supplier: UUID } as Row, SUPPLIER)).toBe('');
    rememberLookupLabel(PARTY, UUID, 'Acme');
    expect(rowLabelOf({ id: UUID, supplier: UUID, name: 'Nombre' } as Row, SUPPLIER)).toBe('Acme');
  });

  it('sin lookup: el valor, si falta row.name, si falta row.id; todo nulo da vacío; el vacío se queda', () => {
    expect(rowLabelOf({ id: 'i', name: 'n', code: 'c' } as Row, config('code'))).toBe('c');
    expect(rowLabelOf({ id: 'i', name: 'n' } as Row, config('code'))).toBe('n');
    expect(rowLabelOf({ id: 'i', code: null } as Row, config('code'))).toBe('i');
    expect(rowLabelOf({ id: 4, code: 0 } as unknown as Row, config('code'))).toBe('0');
    expect(rowLabelOf({ id: null } as unknown as Row, config('code'))).toBe('');
    expect(rowLabelOf({ id: undefined } as unknown as Row, config('code'))).toBe('');
    expect(rowLabelOf({ id: 'i', code: '' } as Row, config('code'))).toBe('');
  });
});

describe('recordLabelOr', () => {
  it('la etiqueta; sin ella, la reserva; sin fila, la reserva', () => {
    expect(recordLabelOr({ id: '1', name: 'Sede' } as Row, TEXT, 'f')).toBe('Sede');
    expect(recordLabelOr({ id: '1' } as Row, TEXT, 'f')).toBe('f');
    expect(recordLabelOr({ id: '1', supplier: UUID } as Row, SUPPLIER, 'f')).toBe('f');
    expect(recordLabelOr(undefined, TEXT, 'f')).toBe('f');
  });
});

describe('NO_LOOKUP', () => {
  it('no tiene lookup, es text y está congelado', () => {
    expect(NO_LOOKUP).toEqual({ field: '', label: { literal: '' }, kind: 'text', required: false, editable: false });
    expect(NO_LOOKUP.lookup).toBeUndefined();
    expect(Object.isFrozen(NO_LOOKUP)).toBe(true);
    expect(Object.isFrozen(NO_LOOKUP.label)).toBe(true);
  });
});
