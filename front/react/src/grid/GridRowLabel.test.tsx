// Nombre accesible de la fila cuando el `displayField` es un lookup (Proveedores: el id del party). Humo
// del 2026-11-28: la fila se anunciaba con el UUID del party.
import { waitFor } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Row } from '../contracts';
import { clearLookupCache, rememberLookupLabel } from '../fields/lookup-cache';
import { resetGridStores } from './store';
import { createTestApi, mock, realConfig, renderGrid, setupMockServer, stubLayout } from './test-utils';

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

/** El botón del menú de acciones de la fila (`actions.open`): el último control con nombre de la fila. */
function actionsLabel(row: HTMLElement): string {
  const named = [...row.querySelectorAll('button[aria-label]')];
  return named.at(-1)?.getAttribute('aria-label') ?? '';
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

  it('sin caché ni interacción, la fila toma el nombre del party cuando llega la etiqueta', async () => {
    // El GET del party se resuelve después del primer pintado; nadie toca la fila.
    const base = createTestApi();
    const get = vi.fn(async (config: Parameters<typeof base.get>[0], id: string) => {
      if (config.id !== 'party') return base.get(config, id);
      await new Promise((resolve) => setTimeout(resolve, 20));
      return { id, name: partyName(id) } as Row;
    });
    const h = renderGrid({ config: realConfig('supplier', OVERLAY), api: { ...base, get } });
    await h.ready();
    const row = h.rows()[0]!;
    const name = partyName(suppliers().find((s) => s.id === row.dataset.kxRow)!.supplier);
    await waitFor(() => {
      const current = h.rows()[0]!;
      expect(selectLabels([current])[0]).toContain(name);
      expect(actionsLabel(current)).toContain(name);
    });
  });
});

describe('GridView · nombre accesible de la fila sin lookup en el displayField', () => {
  /** API de prueba cuya lista quita (pone a null) los campos dados de cada fila. */
  function apiWithout(...fields: string[]) {
    const base = createTestApi();
    const list = vi.fn(async (...args: Parameters<typeof base.list>) => {
      const page = await base.list(...args);
      return { ...page, items: page.items.map((item) => ({ ...item, ...Object.fromEntries(fields.map((f) => [f, null])) })) };
    });
    return { ...base, list };
  }

  it('con el displayField nulo, la casilla y el menú caen en row.name', async () => {
    const config = { ...realConfig('product'), displayField: 'sku' };
    const h = renderGrid({ config, api: apiWithout('sku') });
    await h.ready();
    const row = h.rows()[0]!;
    const name = String((mock.data.products as Row[]).find((p) => p.id === row.dataset.kxRow)!.name);
    expect(name).not.toBe('');
    expect(selectLabels([row])[0]).toContain(name);
    expect(actionsLabel(row)).toContain(name);
  });

  it('con el displayField y el nombre nulos, la casilla y el menú caen en row.id', async () => {
    const h = renderGrid({ config: realConfig('product'), api: apiWithout('name') });
    await h.ready();
    const row = h.rows()[0]!;
    const id = row.dataset.kxRow!;
    expect(selectLabels([row])[0]).toContain(id);
    expect(actionsLabel(row)).toContain(id);
  });
});
