/**
 * Reads the JSON Schema an OpenAPI import stored for a request's success response, and turns it
 * into the two things the editor needs: a flat list of fields (for the test builder's field
 * picker) and a TypeScript type (for completion in scripts). Everything here is defensive: the
 * text may be missing, damaged or odd, and then there is simply nothing to suggest.
 */

export interface SchemaNode {
  type?: string | string[];
  format?: string;
  description?: string;
  nullable?: boolean;
  enum?: unknown[];
  properties?: Record<string, SchemaNode>;
  required?: string[];
  items?: SchemaNode;
  additionalProperties?: SchemaNode;
  oneOf?: SchemaNode[];
  anyOf?: SchemaNode[];
}

export interface ResponseField {
  /** Path as the builder writes it, e.g. `data.items[0].id`. Empty for the whole body. */
  path: string;
  /** string, number, integer, boolean, object, array, or a union like `string | null`. */
  type: string;
  required: boolean;
  description?: string;
  enum?: unknown[];
}

const MAX_FIELDS = 300;
const MAX_DEPTH = 6;

export function parseResponseSchema(text: string | undefined): SchemaNode | null {
  if (text === undefined || text.trim() === '') return null;

  try {
    const parsed: unknown = JSON.parse(text);

    return typeof parsed === 'object' && parsed !== null ? (parsed) : null;
  } catch {
    return null;
  }
}

function typeLabel(node: SchemaNode): string {
  const base = Array.isArray(node.type) ? node.type.join(' | ') : (node.type ?? '');

  if (base === '' && node.oneOf) return node.oneOf.map(typeLabel).join(' | ');
  if (base === '' && node.anyOf) return node.anyOf.map(typeLabel).join(' | ');

  const label = base === '' ? 'any' : base;

  return node.nullable ? `${label} | null` : label;
}

/** The first branch of a union, so a field picker can still look inside `oneOf` bodies. */
function resolve(node: SchemaNode): SchemaNode {
  if (node.properties ?? node.items) return node;

  const branch = node.oneOf?.[0] ?? node.anyOf?.[0];

  return branch ?? node;
}

/** Every field of the response, parents before children, arrays as `name[0]`. */
export function schemaFields(schema: SchemaNode | null): ResponseField[] {
  if (!schema) return [];

  const out: ResponseField[] = [];

  const walk = (node: SchemaNode, path: string, required: boolean, depth: number) => {
    if (out.length >= MAX_FIELDS) return;

    out.push({
      path,
      type: typeLabel(node),
      required,
      description: node.description,
      enum: node.enum,
    });

    if (depth >= MAX_DEPTH) return;

    const inner = resolve(node);

    if (inner.properties) {
      const need = new Set(inner.required ?? []);

      for (const [key, child] of Object.entries(inner.properties)) {
        const piece = /^[A-Za-z_$][\w$]*$/.test(key) ? key : `["${key}"]`;
        const next =
          path === '' ? piece : piece.startsWith('[') ? `${path}${piece}` : `${path}.${piece}`;

        walk(child, next, need.has(key), depth + 1);
      }
    }

    if (inner.items) walk(inner.items, `${path}[0]`, true, depth + 1);
  };

  walk(schema, '', true, 0);

  return out;
}

// ---------------------------------------------------------------- TypeScript

const PRIMITIVE: Record<string, string> = {
  string: 'string',
  number: 'number',
  integer: 'number',
  boolean: 'boolean',
  null: 'null',
};

function tsString(text: string): string {
  return JSON.stringify(text);
}

function tsType(node: SchemaNode, indent: string, depth: number): string {
  if (depth > MAX_DEPTH + 2) return 'unknown';

  let result: string;

  if (node.enum && node.enum.length > 0) {
    result = node.enum
      .map((v) => (typeof v === 'string' ? tsString(v) : JSON.stringify(v)))
      .join(' | ');
  } else if (node.properties || node.type === 'object') {
    const need = new Set(node.required ?? []);
    const entries = Object.entries(node.properties ?? {});
    const inner = `${indent}  `;

    if (entries.length === 0) {
      result = node.additionalProperties
        ? `Record<string, ${tsType(node.additionalProperties, indent, depth + 1)}>`
        : 'Record<string, unknown>';
    } else {
      const lines = entries.map(([key, child]) => {
        const name = /^[A-Za-z_$][\w$]*$/.test(key) ? key : tsString(key);
        const doc = child.description ? `${inner}/** ${child.description.replace(/\*\//g, '* /')} */\n` : '';

        return `${doc}${inner}${name}${need.has(key) ? '' : '?'}: ${tsType(child, inner, depth + 1)};`;
      });

      // Extra keys are allowed when the schema says so; `unknown` keeps every listed property valid.
      if (node.additionalProperties) lines.push(`${inner}[key: string]: unknown;`);

      result = `{\n${lines.join('\n')}\n${indent}}`;
    }
  } else if (node.type === 'array' || node.items) {
    const item = node.items ? tsType(node.items, indent, depth + 1) : 'unknown';

    result = /^[\w.]+$/.test(item) ? `${item}[]` : `Array<${item}>`;
  } else if (typeof node.type === 'string' && node.type in PRIMITIVE) {
    result = PRIMITIVE[node.type] ?? 'unknown';
  } else if (Array.isArray(node.type)) {
    result = node.type.map((t) => PRIMITIVE[t] ?? 'unknown').join(' | ');
  } else if (node.oneOf ?? node.anyOf) {
    result = (node.oneOf ?? node.anyOf ?? []).map((n) => tsType(n, indent, depth + 1)).join(' | ');
  } else {
    result = 'unknown';
  }

  return node.nullable ? `${result} | null` : result;
}

/** A TypeScript type for the response body, or `any` when nothing is known. */
export function schemaToTypeScript(schema: SchemaNode | null, name = 'TapaResponseBody'): string {
  if (!schema) return `type ${name} = any;`;

  return `type ${name} = ${tsType(schema, '', 0)};`;
}
