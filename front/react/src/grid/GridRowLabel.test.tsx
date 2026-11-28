// Nombre accesible de la fila cuando el `displayField` es un lookup (Proveedores: el id del party). Humo
// del 2026-11-28: la fila se anunciaba con el UUID del party.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Row } from '../contracts';
import { clearLookupCache, rememberLookupLabel } from '../fields/lookup-cache';
import { resetGridStores } from './store';
import { mock, realConfig, renderGrid, setupMockServer, stubLayout } from './test-utils';

setupMockServer();

const PARTY = { entity: 'party', valueField: 'id', displayField: 'name' };
const OVERLAY = {
  grid: { columns: [{ field: 'supplier', type: 'lookup', lookupEntity: 'party', lookupValueField: 'id', lookupDisplayField: 'name' }] },
};
const UUID = /[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}/i;

let restoreLayout: () => void;
beforeEach(() => {
  clearLookupCache();
  restoreLayout = stubLayout();
});
afterEach(() => {
  restoreLayout();
  resetGridStores();
  vi.restoreAllMocks();
});

function suppliers(): Row[] {
  return mock.data.suppliers as Row[];
}

function partyName(id: unknown): string {
  return String(mock.data.parties.find((p) => p.id === id)?.name);
}

/** El checkbox de selección de cada fila se llama «Seleccionar <etiqueta>». */
function selectLabels(rows: HTMLElement[]): string[] {
  return rows.map((row) => row.querySelector('input[type="checkbox"]')?.getAttribute('aria-label') ?? '');
}

describe('GridView · nombre accesible de la fila con displayField lookup', () => {
  it('con la caché llena, la fila del proveedor se nombra con el nombre del party', async () => {
    for (const s of suppliers()) rememberLookupLabel(PARTY, String(s.supplier), partyName(s.supplier));
    const h = renderGrid({ config: realConfig('supplier', OVERLAY) });
    await h.ready();
    const rows = h.rows();
    expect(rows.length).toBeGreaterThan(0);
    const labels = selectLabels(rows);
    const first = suppliers().find((s) => s.id === rows[0]!.dataset.kxRow)!;
    expect(labels[0]).toContain(partyName(first.supplier));
    for (const label of labels) expect(label).not.toMatch(UUID);
  });

  it('sin caché, el nombre accesible nunca es el UUID', async () => {
    const h = renderGrid({ config: realConfig('supplier', OVERLAY) });
    await h.ready();
    for (const label of selectLabels(h.rows())) expect(label).not.toMatch(UUID);
  });
});
