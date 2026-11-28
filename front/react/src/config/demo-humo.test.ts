// Humo del front contra Go (2026-11-28): la retención de Proveedores con formato local y los estados de
// Puestos con los identificadores de Go. Lee la configuración real de la demo.
import { existsSync, readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { describe, expect, it } from 'vitest';
import type { EntityConfig, FieldDef } from '../contracts';
import { getCodec } from '../fields/codecs';
import { loadDemoReport, readDemoJson } from './__fixtures__/demo-config';

const STATUS_KEYS = ['active', 'inactive', 'vacant', 'frozen', 'pendingApproval', 'budgeted'];

function fieldsOf(sections: { fields: FieldDef[] }[] | undefined, name: string): FieldDef[] {
  return (sections ?? []).flatMap((s) => s.fields).filter((f) => f.field === name);
}

/** Los identificadores de `WellKnownPositionStatuses` de Go, en su orden. */
function goPositionStatuses(): string[] {
  const ruta = fileURLToPath(new URL('../../../../contexts/hr/domain/wellknown.go', import.meta.url));
  expect(existsSync(ruta), 'falta contexts/hr/domain/wellknown.go: esta prueba depende del árbol de Go').toBe(true);
  const source = readFileSync(ruta, 'utf8');
  const body = /func WellKnownPositionStatuses\(\)[\s\S]*?\n}/.exec(source)?.[0] ?? '';
  const ids = [...body.matchAll(/MustPositionStatusID\("([0-9a-f-]{36})"\)/g)].map((m) => m[1]!);
  expect(ids, 'WellKnownPositionStatuses debería dar 6 identificadores: ¿ha cambiado su formato en Go?').toHaveLength(6);
  return ids;
}

describe('demo: retención de Proveedores', () => {
  it('es decimal con formato 0.00 en la columna, el formulario y el detalle, con límites 0..50 al editar', async () => {
    const { manifest } = await loadDemoReport();
    const supplier = manifest.entities.supplier as EntityConfig;
    const column = supplier.columns.find((c) => c.field === 'withholdingRate')!;
    expect(column).toMatchObject({ kind: 'decimal', format: '0.00' });
    const form = fieldsOf(supplier.form?.sections, 'withholdingRate');
    const detail = fieldsOf(supplier.detail.sections, 'withholdingRate');
    expect(form).toHaveLength(1);
    expect(detail).toHaveLength(1);
    for (const def of [...form, ...detail]) expect(def).toMatchObject({ kind: 'decimal', format: '0.00', min: 0, max: 50 });
  });

  it('se ve con el formato local: 15,00 y 0,00 en español', async () => {
    const { manifest } = await loadDemoReport();
    const def = manifest.entities.supplier!.columns.find((c) => c.field === 'withholdingRate')!;
    const codec = getCodec('decimal');
    expect(codec.format('15.00', def, 'es')).toBe('15,00');
    expect(codec.format('0', def, 'es')).toBe('0,00');
    expect(codec.format('7.5', def, 'en')).toBe('7.50');
  });
});

describe('demo: estados de Puestos', () => {
  it('la columna status es una insignia con los seis identificadores de Go, en su orden', async () => {
    const ids = goPositionStatuses();
    const { manifest } = await loadDemoReport();
    const position = manifest.entities.position as EntityConfig;
    const column = position.columns.find((c) => c.field === 'status')!;
    expect(column.kind).toBe('badge');
    expect(column.options!.map((o) => o.value)).toEqual(ids);
    expect(column.options!.map((o) => o.label.key)).toEqual(STATUS_KEYS.map((k) => `entities.position.status.${k}`));
    expect(position.columns.some((c) => c.field === 'statusName')).toBe(false);
  });

  it('el detalle y el filtro usan las mismas opciones, y el árbol pinta la insignia de status', async () => {
    const ids = goPositionStatuses();
    const { manifest } = await loadDemoReport();
    const position = manifest.entities.position as EntityConfig;
    const detail = fieldsOf(position.detail.sections, 'status');
    expect(detail).toHaveLength(1);
    expect(detail[0]).toMatchObject({ kind: 'select', editable: false });
    expect(detail[0]!.options!.map((o) => o.value)).toEqual(ids);
    const filter = position.filters.find((f) => f.field === 'status')!;
    expect(filter.options!.map((o) => o.value)).toEqual(ids);
    const tree = position.views.find((v) => v.kind === 'tree') as { badgeField?: string } | undefined;
    expect(tree?.badgeField).toBe('status');
  });

  it('las seis claves de estado existen en es, en y ar', () => {
    for (const lang of ['es', 'en', 'ar']) {
      const dict = readDemoJson<{ entities: { position: { status: Record<string, string>; columns?: Record<string, string> } } }>(`i18n/${lang}.json`);
      const status = dict.entities.position.status;
      expect(Object.keys(status), lang).toEqual(STATUS_KEYS);
      for (const key of STATUS_KEYS) expect(status[key], `${lang}: ${key}`).toBeTruthy();
    }
  });
});
