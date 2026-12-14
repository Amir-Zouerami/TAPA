import type { KeyValue, Collection, Environment } from '@/shared/types/domain';

import fakerCatalog from './fakerCatalog.json';

export type VariableSource =
  'environment' | 'global' | 'collection' | 'built-in' | 'faker';

export interface VariableSuggestion {
  name: string;
  source: VariableSource;
  /** Short explanation shown beside the name. */
  hint?: string;
}

/** Generators the backend evaluates once per send (see `evalBuiltInGenerator`). */
export const BUILT_IN_VARIABLES: readonly VariableSuggestion[] = [
  { name: '$uuid', source: 'built-in', hint: 'random UUID v4' },
  { name: '$timestamp', source: 'built-in', hint: 'Unix seconds' },
  { name: '$isoTimestamp', source: 'built-in', hint: 'RFC 3339, UTC' },
  { name: '$randomInt', source: 'built-in', hint: '0 to 99999' },
  { name: '$randomEmail', source: 'built-in', hint: 'user.N@example.com' },
];

/**
 * Every `{{$faker.module.method}}` generator (English), plus the Persian set as
 * `{{$faker.fa.module.method}}`. Generated from the same catalog the backend uses.
 */
export const FAKER_VARIABLES: readonly VariableSuggestion[] = Object.entries(
  fakerCatalog.modules,
).flatMap(([module, methods]) =>
  methods.flatMap((method) => [
    {
      name: `$faker.${module}.${method}`,
      source: 'faker' as const,
      hint: 'fake data',
    },
    {
      name: `$faker.fa.${module}.${method}`,
      source: 'faker' as const,
      hint: 'fake data (Persian)',
    },
  ]),
);

const SOURCE_RANK: Record<VariableSource, number> = {
  environment: 0,
  collection: 1,
  global: 2,
  'built-in': 3,
  faker: 4,
};

/** A `{{` before the caret that has not been closed yet. */
export interface OpenTemplate {
  /** Index just after the `{{`, where the variable name starts. */
  start: number;
  /** What was typed so far, without surrounding spaces. */
  prefix: string;
}

const NAME_CHARS = /^[\w$.\- ]*$/;

/**
 * Finds the variable reference being typed at `caret`, if any: the nearest `{{`
 * before it with only name characters in between and no `}}` yet.
 */
export function findOpenTemplate(
  text: string,
  caret: number,
): OpenTemplate | null {
  const before = text.slice(0, caret);
  const open = before.lastIndexOf('{{');

  if (open === -1) return null;

  const typed = before.slice(open + 2);

  if (!NAME_CHARS.test(typed)) return null;

  return { start: open + 2, prefix: typed.trim() };
}

/** Names that match the prefix (starts-with first, then contains), best sources first. */
export function filterSuggestions(
  all: readonly VariableSuggestion[],
  prefix: string,
  limit = 8,
): VariableSuggestion[] {
  const q = prefix.toLowerCase();

  const bare = q.replace(/^\$/, '');

  const scored = all.flatMap((item) => {
    const name = item.name.toLowerCase();

    // The several hundred fake-data names only show once the user starts typing one
    // ($f, faker, faker.person...), and only by prefix, so they never crowd out real variables.
    if (item.source === 'faker') {
      if (q === '' || name === q) return [];

      return name.replace(/^\$/, '').startsWith(bare) ? [{ item, score: 0 }] : [];
    }

    if (q === '') return [{ item, score: 2 }];
    if (name === q) return []; // already typed in full; nothing to complete
    if (name.startsWith(q)) return [{ item, score: 0 }];
    if (name.includes(q)) return [{ item, score: 1 }];

    return [];
  });

  scored.sort(
    (a, b) =>
      a.score - b.score ||
      SOURCE_RANK[a.item.source] - SOURCE_RANK[b.item.source] ||
      a.item.name.localeCompare(b.item.name),
  );

  return scored.slice(0, limit).map((s) => s.item);
}

export interface AppliedSuggestion {
  text: string;
  caret: number;
}

/** Inserts `name` in place of what was typed after `{{`, closing the braces if needed. */
export function applySuggestion(
  text: string,
  caret: number,
  open: OpenTemplate,
  name: string,
): AppliedSuggestion {
  const after = text.slice(caret);
  const closed = after.startsWith('}}');
  const insert = closed ? name : `${name}}}`;
  const next = text.slice(0, open.start) + insert + after;

  // The caret goes after the closing braces, whether they were typed or just added.
  return { text: next, caret: open.start + name.length + 2 };
}

function enabledNames(rows: readonly KeyValue[]): string[] {
  return rows
    .filter((r) => r.enabled && r.key.trim() !== '')
    .map((r) => r.key.trim());
}

/**
 * Every variable a request of `collection` can reference: the active
 * environment, the collection's own variables, global environments, and the
 * built-in generators. A name defined in several places is listed once, under
 * the scope that wins.
 */
export function collectVariableSuggestions(
  environments: readonly Environment[],
  activeEnvId: string,
  collection: Pick<Collection, 'variables'> | undefined,
): VariableSuggestion[] {
  const out = new Map<string, VariableSuggestion>();

  const add = (names: string[], source: VariableSource) => {
    for (const name of names) {
      if (!out.has(name)) out.set(name, { name, source });
    }
  };

  const active = environments.find((e) => e.id === activeEnvId && !e.isGlobal);

  if (active) add(enabledNames(active.variables), 'environment');

  if (collection) add(enabledNames(collection.variables), 'collection');

  for (const env of environments) {
    if (env.isGlobal) add(enabledNames(env.variables), 'global');
  }

  for (const builtIn of [...BUILT_IN_VARIABLES, ...FAKER_VARIABLES]) {
    if (!out.has(builtIn.name)) out.set(builtIn.name, builtIn);
  }

  return [...out.values()];
}
