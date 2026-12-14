import ts from 'typescript';
import { it, expect, describe } from 'vitest';

import {
  schemaFields,
  type SchemaNode,
  schemaToTypeScript,
  parseResponseSchema,
} from './responseSchema';

const invoice: SchemaNode = {
  type: 'object',
  required: ['id', 'status'],
  properties: {
    id: { type: 'string', description: 'Invoice id' },
    status: { type: 'string', enum: ['draft', 'open', 'paid'] },
    total: { type: 'number', format: 'double' },
    note: { type: 'string', nullable: true },
    'x-trace': { type: 'string' },
    lines: {
      type: 'array',
      items: {
        type: 'object',
        required: ['sku'],
        properties: { sku: { type: 'string' }, qty: { type: 'integer' } },
      },
    },
  },
};

describe('parseResponseSchema', () => {
  it('returns null for missing, damaged or non-object text', () => {
    expect(parseResponseSchema(undefined)).toBeNull();
    expect(parseResponseSchema('')).toBeNull();
    expect(parseResponseSchema('{nope')).toBeNull();
    expect(parseResponseSchema('42')).toBeNull();
    expect(parseResponseSchema('{"type":"object"}')).toEqual({ type: 'object' });
  });
});

describe('schemaFields', () => {
  const fields = schemaFields(invoice);
  const byPath = Object.fromEntries(fields.map((f) => [f.path, f]));

  it('lists the body and every nested field, parents first', () => {
    expect(fields.map((f) => f.path)).toEqual([
      '',
      'id',
      'status',
      'total',
      'note',
      '["x-trace"]',
      'lines',
      'lines[0]',
      'lines[0].sku',
      'lines[0].qty',
    ]);
  });

  it('knows types, required fields, enums and notes', () => {
    expect(byPath.id).toMatchObject({ type: 'string', required: true, description: 'Invoice id' });
    expect(byPath.total).toMatchObject({ type: 'number', required: false });
    expect(byPath.note?.type).toBe('string | null');
    expect(byPath.status?.enum).toEqual(['draft', 'open', 'paid']);
    expect(byPath['lines[0].sku']?.required).toBe(true);
  });

  it('looks inside the first branch of a union', () => {
    const union: SchemaNode = { oneOf: [{ type: 'object', properties: { a: { type: 'string' } } }, { type: 'string' }] };
    expect(schemaFields(union).map((f) => f.path)).toEqual(['', 'a']);
  });

  it('stays bounded for huge schemas', () => {
    const wide: SchemaNode = {
      type: 'object',
      properties: Object.fromEntries(Array.from({ length: 1000 }, (_, i) => [`f${String(i)}`, { type: 'string' }])),
    };
    expect(schemaFields(wide).length).toBeLessThanOrEqual(300);
    expect(schemaFields(null)).toEqual([]);
  });
});

describe('schemaToTypeScript', () => {
  const text = schemaToTypeScript(invoice, 'Invoice');

  it('writes readable types', () => {
    expect(text).toContain('type Invoice = {');
    expect(text).toContain('id: string;');
    expect(text).toContain('status: "draft" | "open" | "paid";');
    expect(text).toContain('total?: number;');
    expect(text).toContain('note?: string | null;');
    expect(text).toContain('"x-trace"?: string;');
    expect(text).toContain('lines?: Array<{');
    expect(text).toContain('/** Invoice id */');
  });

  it('is valid TypeScript', () => {
    const out = ts.transpileModule(text, { reportDiagnostics: true });
    expect(out.diagnostics ?? []).toEqual([]);
  });

  it('falls back to any', () => {
    expect(schemaToTypeScript(null)).toBe('type TapaResponseBody = any;');
    expect(schemaToTypeScript({})).toBe('type TapaResponseBody = unknown;');
  });

  it('keeps extra keys open next to listed properties', () => {
    const open = schemaToTypeScript({
      type: 'object',
      properties: { a: { type: 'string' } },
      additionalProperties: { type: 'number' },
    });
    expect(open).toContain('a?: string;');
    expect(open).toContain('[key: string]: unknown;');
    expect(ts.transpileModule(open, { reportDiagnostics: true }).diagnostics ?? []).toEqual([]);
  });

  it('handles arrays, maps and unions', () => {
    expect(schemaToTypeScript({ type: 'array', items: { type: 'string' } })).toBe('type TapaResponseBody = string[];');
    expect(schemaToTypeScript({ type: 'object', additionalProperties: { type: 'number' } })).toBe(
      'type TapaResponseBody = Record<string, number>;',
    );
    expect(schemaToTypeScript({ oneOf: [{ type: 'string' }, { type: 'number' }] })).toBe(
      'type TapaResponseBody = string | number;',
    );
  });
});
