// Bundles Vitest's assertion engine (@vitest/expect on chai) into one script that the Go side
// loads into every script run that uses Tapa.expect. Run with: npm run build:expect
import { build } from 'rolldown';
import { mkdirSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const here = dirname(fileURLToPath(import.meta.url));
const outDir = resolve(here, '../../internal/adapters/scripting/expectengine');
mkdirSync(outDir, { recursive: true });

await build({
  input: resolve(here, 'expect/entry.js'),
  platform: 'neutral',
  transform: { target: 'es2019' },
  output: { file: resolve(outDir, 'bundle.js'), format: 'iife', minify: true },
});

console.log('expect bundle written');
