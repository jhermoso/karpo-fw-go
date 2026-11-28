import { describe, expect, it } from 'vitest';
import type { FieldDefExt, SectionDefExt, ColumnDefExt } from './types';
import { loadDemoReport } from './__fixtures__/demo-config';
import { canInheritChoice, inheritChoices, inheritMessage, isClosedChoice } from './inherit-options';
import { normalizeEntityConfig } from './normalize';

const INHERIT = /hereda el tipo/;

function field(over: Partial<FieldDefExt> & { field: string }): FieldDefExt {
  return { label: { literal: over.field }, kind: 'text', required: false, editable: true, ...over };
}

function column(over: Partial<ColumnDefExt> & { field: string }): ColumnDefExt {
  return { ...field(over), sortable: false, ...over } as ColumnDefExt;
}

function section(fields: FieldDefExt[], id = 'main'): SectionDefExt {
  return { id, title: { literal: id }, columns: 2, collapsible: false, collapsed: false, fields };
}

const OPTS = [
  { value: 'a', label: { literal: 'A', key: 'k.a' }, tone: 'success' as const, icon: 'check' },
  { value: 'b', label: { literal: 'B' } },
];

describe('inherit-options: la configuración real de la demo', () => {
  it('supplier: el detalle de category es select con las 10 opciones de form y sus claves', async () => {
    const { manifest } = await loadDemoReport();
    const supplier = manifest.entities.supplier!;
    const formCat = supplier.form!.sections.flatMap((s) => s.fields).find((f) => f.field === 'category')!;
    const detailCat = supplier.detail.sections.flatMap((s) => s.fields).find((f) => f.field === 'category')!;
    expect(detailCat.kind).toBe('select');
    expect(detailCat.options).toHaveLength(10);
    expect(detailCat.options!.map((o) => o.value)).toEqual(formCat.options!.map((o) => o.value));
    for (const o of detailCat.options!) expect(o.label.key).toBe(`entities.supplier.options.category.${o.value}`);
  });

  it('supplier: la columna category es select, con las mismas 10 opciones, y editable', async () => {
    const { manifest } = await loadDemoReport();
    const supplier = manifest.entities.supplier!;
    const col = supplier.columns.find((c) => c.field === 'category')!;
    expect(col.kind).toBe('select');
    expect(col.options!.map((o) => o.value)).toEqual([
      'goods', 'rent', 'repairs', 'professional-services', 'transport', 'insurance', 'advertising', 'supplies', 'other-services', 'fixed-asset',
    ]);
    expect(col.editable).toBe(true);
  });

  it('asset: la columna y el detalle de class son select con las opciones de form; el detalle sigue sin editarse', async () => {
    const { manifest } = await loadDemoReport();
    const asset = manifest.entities.asset!;
    const formClass = asset.form!.sections.flatMap((s) => s.fields).find((f) => f.field === 'class')!;
    const values = formClass.options!.map((o) => o.value);
    expect(values.length).toBeGreaterThan(0);
    const col = asset.columns.find((c) => c.field === 'class')!;
    const det = asset.detail.sections.flatMap((s) => s.fields).find((f) => f.field === 'class')!;
    expect(col.kind).toBe('select');
    expect(col.options!.map((o) => o.value)).toEqual(values);
    expect(det.kind).toBe('select');
    expect(det.options!.map((o) => o.value)).toEqual(values);
    expect(det.editable).toBe(false);
  });

  it('en toda la demo sólo heredan supplier.category y asset.class: 4 avisos info con ruta y mensaje exactos', async () => {
    const { manifest } = await loadDemoReport();
    const found: string[] = [];
    for (const [id, entity] of Object.entries(manifest.entities)) {
      for (const w of entity.warnings) {
        if (!INHERIT.test(w.message)) continue;
        expect(w.severity).toBe('info');
        found.push(`${id} ${w.path} ${w.message}`);
      }
    }
    const asset = manifest.entities.asset!;
    const supplier = manifest.entities.supplier!;
    const colIndex = (e: typeof asset, f: string) => e.columns.findIndex((c) => c.field === f);
    const detailPath = (e: typeof asset, f: string) => {
      for (const [i, s] of e.detail.sections.entries()) {
        const j = s.fields.findIndex((x) => x.field === f);
        if (j >= 0) return `detail.sections[${i}].fields[${j}]`;
      }
      return '';
    };
    expect(found.sort()).toEqual(
      [
        `asset ${detailPath(asset, 'class')} el campo \`class\` hereda el tipo \`select\` y sus opciones de \`form\``,
        `asset grid.columns[${colIndex(asset, 'class')}] el campo \`class\` hereda el tipo \`select\` y sus opciones de \`form\``,
        `supplier ${detailPath(supplier, 'category')} el campo \`category\` hereda el tipo \`select\` y sus opciones de \`form\``,
        `supplier grid.columns[${colIndex(supplier, 'category')}] el campo \`category\` hereda el tipo \`select\` y sus opciones de \`form\``,
      ].sort(),
    );
  });
});

describe('inherit-options: reglas', () => {
  it('isClosedChoice: select o multiselect con opciones y sin lookup', () => {
    expect(isClosedChoice(field({ field: 'x', kind: 'select', options: OPTS }))).toBe(true);
    expect(isClosedChoice(field({ field: 'x', kind: 'multiselect', options: OPTS }))).toBe(true);
    expect(isClosedChoice(field({ field: 'x', kind: 'select', options: [] }))).toBe(false);
    expect(isClosedChoice(field({ field: 'x', kind: 'select' }))).toBe(false);
    expect(isClosedChoice(field({ field: 'x', kind: 'badge', options: OPTS }))).toBe(false);
    expect(isClosedChoice(field({ field: 'x', kind: 'text', options: OPTS }))).toBe(false);
    expect(
      isClosedChoice(field({ field: 'x', kind: 'select', options: OPTS, lookup: { entity: 'p', valueField: 'id', displayField: 'name' } })),
    ).toBe(false);
  });

  it('canInheritChoice: sólo text sin opciones y sin lookup', () => {
    expect(canInheritChoice(field({ field: 'x' }))).toBe(true);
    expect(canInheritChoice(field({ field: 'x', options: [] }))).toBe(true);
    expect(canInheritChoice(field({ field: 'x', options: OPTS }))).toBe(false);
    expect(canInheritChoice(field({ field: 'x', kind: 'number' }))).toBe(false);
    expect(canInheritChoice(field({ field: 'x', lookup: { entity: 'p', valueField: 'id', displayField: 'name' } }))).toBe(false);
  });

  it('inheritMessage da el texto exacto', () => {
    expect(inheritMessage('category', 'select', 'form')).toBe('el campo `category` hereda el tipo `select` y sus opciones de `form`');
    expect(inheritMessage('tags', 'multiselect', 'detail')).toBe('el campo `tags` hereda el tipo `multiselect` y sus opciones de `detail`');
  });

  it('casos negativos: opciones propias, lookup, checkbox/badge, sin homónimo, fuente lookup o vacía', () => {
    const lookup = { entity: 'p', valueField: 'id', displayField: 'name' };
    const own = [{ value: 'z', label: { literal: 'Z' } }];
    const detail = [
      section([
        field({ field: 'own', options: own }),
        field({ field: 'lk', kind: 'lookup', lookup }),
        field({ field: 'flag', kind: 'boolean' }),
        field({ field: 'tone', kind: 'badge' }),
        field({ field: 'alone' }),
        field({ field: 'fromLookup' }),
        field({ field: 'fromEmpty' }),
      ]),
    ];
    const form = [
      section([
        field({ field: 'own', kind: 'select', options: OPTS }),
        field({ field: 'lk', kind: 'select', options: OPTS }),
        field({ field: 'flag', kind: 'select', options: OPTS }),
        field({ field: 'tone', kind: 'select', options: OPTS }),
        field({ field: 'fromLookup', kind: 'select', options: OPTS, lookup }),
        field({ field: 'fromEmpty', kind: 'select', options: [] }),
      ]),
    ];
    const result = inheritChoices(detail, [], form);
    expect(result).toEqual([]);
    const kinds = detail[0]!.fields.map((f) => f.kind);
    expect(kinds).toEqual(['text', 'lookup', 'boolean', 'badge', 'text', 'text', 'text']);
    expect(detail[0]!.fields[0]!.options).toEqual(own);
  });

  it('el detalle hereda de form con copia profunda, y la columna también; no toca editable ni label', () => {
    const detail = [section([field({ field: 'x', editable: false, label: { literal: 'Detalle' } })])];
    const columns = [column({ field: 'y' }), column({ field: 'x', editable: false })];
    const form = [section([field({ field: 'x', kind: 'select', options: OPTS })])];
    const result = inheritChoices(detail, columns, form);
    expect(result).toEqual([
      { field: 'x', path: 'detail.sections[0].fields[0]', message: inheritMessage('x', 'select', 'form'), from: 'form', kind: 'select' },
      { field: 'x', path: 'grid.columns[1]', message: inheritMessage('x', 'select', 'form'), from: 'form', kind: 'select' },
    ]);
    const det = detail[0]!.fields[0]!;
    expect(det).toMatchObject({ kind: 'select', editable: false, label: { literal: 'Detalle' } });
    expect(det.options).toEqual(OPTS);
    expect(columns[1]!.options).toEqual(OPTS);
    expect(columns[1]!.editable).toBe(false);
    expect(columns[0]!.kind).toBe('text');
    det.options![0]!.label.literal = 'cambiado';
    columns[1]!.options![1]!.value = 'cambiado';
    expect(form[0]!.fields[0]!.options![0]!.label.literal).toBe('A');
    expect(form[0]!.fields[0]!.options![1]!.value).toBe('b');
    expect(det.options).not.toBe(columns[1]!.options);
  });

  it('una columna que no es text o que trae opciones no hereda, aunque form tenga el campo cerrado', () => {
    const own = [{ value: 'z', label: { literal: 'Z' } }];
    const columns = [column({ field: 'x', kind: 'badge' }), column({ field: 'y', options: own }), column({ field: 'n', kind: 'number' })];
    const form = [
      section([
        field({ field: 'x', kind: 'select', options: OPTS }),
        field({ field: 'y', kind: 'select', options: OPTS }),
        field({ field: 'n', kind: 'select', options: OPTS }),
      ]),
    ];
    expect(inheritChoices([], columns, form)).toEqual([]);
    expect(columns.map((c) => c.kind)).toEqual(['badge', 'text', 'number']);
    expect(columns[0]!.options).toBeUndefined();
    expect(columns[1]!.options).toEqual(own);
  });

  it('la columna hereda del detalle cuando form no tiene el campo', () => {
    const detail = [section([field({ field: 'x', kind: 'select', options: OPTS })])];
    const columns = [column({ field: 'x' })];
    const result = inheritChoices(detail, columns, [section([field({ field: 'otro' })])]);
    expect(result).toEqual([
      { field: 'x', path: 'grid.columns[0]', message: inheritMessage('x', 'select', 'detail'), from: 'detail', kind: 'select' },
    ]);
    expect(columns[0]!.options).toEqual(OPTS);
  });

  it('sin form: el detalle no tiene fuente y la columna sólo hereda del detalle con opciones propias', () => {
    const detail = [section([field({ field: 'x' }), field({ field: 'z', kind: 'select', options: OPTS }, )])];
    const columns = [column({ field: 'x' }), column({ field: 'z' })];
    const result = inheritChoices(detail, columns, undefined);
    expect(result.map((r) => r.path)).toEqual(['grid.columns[1]']);
    expect(detail[0]!.fields[0]!.kind).toBe('text');
    expect(columns[0]!.kind).toBe('text');
  });

  it('si el field se repite en form gana el primero, aunque el segundo sea cerrado', () => {
    const other = [{ value: 'q', label: { literal: 'Q' } }];
    const detail = [section([field({ field: 'x' }), field({ field: 'w' })])];
    const form = [
      section([field({ field: 'x', kind: 'select', options: OPTS }), field({ field: 'w' })]),
      section([field({ field: 'x', kind: 'select', options: other }), field({ field: 'w', kind: 'select', options: other })], 'b'),
    ];
    const result = inheritChoices(detail, [], form);
    expect(detail[0]!.fields[0]!.options).toEqual(OPTS);
    expect(detail[0]!.fields[1]!.kind).toBe('text');
    expect(result).toHaveLength(1);
  });

  it('multiselect se hereda como multiselect, con tone e icon', () => {
    const detail = [section([field({ field: 'x' })])];
    const columns = [column({ field: 'x' })];
    const result = inheritChoices(detail, columns, [section([field({ field: 'x', kind: 'multiselect', options: OPTS })])]);
    expect(result.map((r) => r.kind)).toEqual(['multiselect', 'multiselect']);
    expect(columns[0]!.kind).toBe('multiselect');
    expect(detail[0]!.fields[0]!.options![0]).toEqual({ value: 'a', label: { literal: 'A', key: 'k.a' }, tone: 'success', icon: 'check' });
  });
});

describe('inherit-options en normalizeEntityConfig', () => {
  const selectForm = {
    sections: [{ id: 'main', fields: [{ field: 'code', type: 'select', options: [{ value: 'a', label: 'A' }] }] }],
  };

  it('sin displayField, la reserva es la primera columna text de antes de heredar', () => {
    const config = normalizeEntityConfig({
      id: 'e',
      apiEndpoint: '/e',
      editable: true,
      grid: {
        columns: [
          { field: 'status', type: 'badge' },
          { field: 'code', type: 'text' },
          { field: 'name', type: 'text' },
        ],
      },
      form: selectForm,
    });
    expect(config.columns.find((c) => c.field === 'code')!.kind).toBe('select');
    expect(config.displayField).toBe('code');
    const infos = config.warnings.filter((w) => INHERIT.test(w.message));
    // El detalle se genera desde form (ya es select): sólo hereda la columna.
    expect(infos).toEqual([{ path: 'grid.columns[1]', message: inheritMessage('code', 'select', 'form'), severity: 'info' }]);
  });

  it('sin displayField y sin columnas text cae en primaryKey y, sin él, en id', () => {
    const base = { id: 'e', apiEndpoint: '/e', grid: { columns: [{ field: 'n', type: 'number' }] } };
    expect(normalizeEntityConfig({ ...base, primaryKey: 'code' }).displayField).toBe('code');
    expect(normalizeEntityConfig(base).displayField).toBe('id');
  });
});
