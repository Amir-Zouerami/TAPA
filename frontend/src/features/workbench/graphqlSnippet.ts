import type {
  GraphQLFieldSummary,
  GraphQLSchemaSummary,
} from '@/shared/types/domain';

const BUILTIN_LEAF_TYPES = new Set(['String', 'Int', 'Float', 'Boolean', 'ID']);
const LEAF_KINDS = new Set(['SCALAR', 'ENUM']);

/** Strips list/non-null wrappers: `[User!]!` becomes `User`. */
export function baseTypeName(typeName: string): string {
  return typeName.replace(/[[\]!]/g, '');
}

/**
 * A field needs a selection set only when its type is an object-like type.
 * The schema's own type kind decides; built-in scalar names are the fallback
 * for types the introspection summary did not list.
 */
export function isLeafType(
  typeName: string,
  schema: GraphQLSchemaSummary,
): boolean {
  const base = baseTypeName(typeName);
  const known = schema.types.find((t) => t.name === base);

  if (known) return LEAF_KINDS.has(known.kind.toUpperCase());

  return BUILTIN_LEAF_TYPES.has(base);
}

/** Builds a starter operation for a root field picked from the schema. */
export function buildOperationStub(
  field: GraphQLFieldSummary,
  operation: 'query' | 'mutation',
  schema: GraphQLSchemaSummary,
): string {
  const argsHint =
    field.args.length > 0
      ? `(${field.args.map((a) => `${a.split(':')[0]?.trim() ?? 'arg'}: null`).join(', ')})`
      : '';
  const selection = isLeafType(field.typeName, schema)
    ? ''
    : ' {\n    __typename\n  }';

  return `${operation} {\n  ${field.name}${argsHint}${selection}\n}`;
}
