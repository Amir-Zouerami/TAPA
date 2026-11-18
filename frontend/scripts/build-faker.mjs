// Bundles @faker-js/faker (English and Persian only) plus our Iran helpers into one script that
// the Go side runs inside goja, and writes a catalog of every generator for autocomplete.
// Run with: npm run build:faker
import { build } from 'rolldown';
import { Faker, base, en, fa } from '@faker-js/faker';
import { mkdirSync, writeFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

import { iranModule } from './faker/iran.js';

const here = dirname(fileURLToPath(import.meta.url));
const outDir = resolve(here, '../../internal/adapters/scripting/faker');
mkdirSync(outDir, { recursive: true });

await build({
  input: resolve(here, 'faker/entry.js'),
  platform: 'neutral',
  // goja runs ES2020 plus a few newer features; lower anything newer.
  transform: { target: 'es2019' },
  output: { file: resolve(outDir, 'bundle.js'), format: 'iife', minify: true },
});

const inst = new Faker({ locale: [en, base] });
inst.iran = iranModule(inst);

const skip = new Set(['constructor', 'seed', 'seedValue', 'defaultRefDate', 'rawDefinitions', 'definitions']);
const catalog = {};
for (const mod of Object.keys(inst).sort()) {
  const target = inst[mod];
  if (skip.has(mod) || mod.startsWith('_') || target === null || typeof target !== 'object') continue;
  const names = new Set();
  let obj = target;
  while (obj && obj !== Object.prototype) {
    for (const name of Object.getOwnPropertyNames(obj)) {
      if (name === 'constructor' || name.startsWith('_')) continue;
      if (typeof target[name] === 'function') names.add(name);
    }
    obj = Object.getPrototypeOf(obj);
  }
  if (names.size > 0) catalog[mod] = [...names].sort();
}

const json = JSON.stringify({ locales: ['en', 'fa'], modules: catalog }, null, 2) + '\n';
writeFileSync(resolve(outDir, 'catalog.json'), json);
writeFileSync(resolve(here, '../src/shared/lib/fakerCatalog.json'), json);
console.log(`faker bundle written: ${Object.keys(catalog).length} modules`);
