// Título de la ficha cuando el `displayField` es un lookup (Proveedores: el id del party). Humo del
// 2026-11-28: la cabecera enseñaba el UUID del party en vez del nombre del proveedor.
import { screen, waitFor } from '@testing-library/react';
import { http, HttpResponse } from 'msw';
import { beforeEach, describe, expect, it } from 'vitest';
import { server, mock } from '../../demo/mocks/node';
import type { Row } from '../contracts';
import { clearLookupCache } from '../fields/lookup-cache';
import { facilityRows, installMockBackend, renderDetail, waitForSheet } from './test-utils';

installMockBackend();

const PARTY_URL = '*/api/parties/:id';

function supplierRow(): Row {
  return { ...(mock.data.suppliers[0] as Row) };
}

function partyName(id: unknown): string {
  return String(mock.data.parties.find((p) => p.id === id)?.name);
}

function heading(): HTMLElement {
  return screen.getByRole('heading', { level: 2 });
}

describe('Ficha · título con un displayField lookup', () => {
  beforeEach(() => clearLookupCache());

  it('en lectura y en edición el título acaba siendo el nombre del party', async () => {
    const record = supplierRow();
    const name = partyName(record.supplier);
    expect(name).not.toBe('undefined');
    await renderDetail({ entity: 'supplier', id: record.id, mode: 'edit' });
    expect(await screen.findByRole('heading', { level: 2, name })).toBeInTheDocument();
  });

  it('mientras el GET está pendiente, el título es el nombre de la entidad y no contiene el UUID', async () => {
    const record = supplierRow();
    let release: () => void = () => undefined;
    const gate = new Promise<void>((resolve) => {
      release = resolve;
    });
    server.use(
      http.get(PARTY_URL, async () => {
        await gate;
        return HttpResponse.json({ id: record.supplier, name: 'Tarde' });
      }),
    );
    await renderDetail({ entity: 'supplier', id: record.id });
    await waitForSheet();
    await waitFor(() => expect(heading()).toHaveTextContent('Proveedor'));
    expect(heading().textContent).not.toContain(String(record.supplier));
    release();
    await waitFor(() => expect(heading()).toHaveTextContent('Tarde'));
  });

  it('si el GET falla, el título es el id del registro', async () => {
    const record = supplierRow();
    server.use(http.get(PARTY_URL, () => HttpResponse.json({ title: 'roto' }, { status: 500 })));
    await renderDetail({ entity: 'supplier', id: record.id });
    await waitFor(() => expect(heading()).toHaveTextContent(String(record.id)));
  });

  it('regresión: con un displayField de texto el título sigue siendo el valor', async () => {
    const record = facilityRows()[0] as Row;
    await renderDetail({ id: record.id });
    expect(await screen.findByRole('heading', { level: 2, name: String(record.name) })).toBeInTheDocument();
  });
});
