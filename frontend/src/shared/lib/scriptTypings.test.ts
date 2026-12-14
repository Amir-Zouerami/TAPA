import ts from 'typescript';
import { it, expect, describe } from 'vitest';

import { SCRIPT_TYPINGS } from './scriptTypings';

describe('script typings', () => {
  it('declare Tapa with the faker modules and Iran helpers', () => {
    expect(SCRIPT_TYPINGS).toContain('declare const Tapa: TapaGlobal');
    expect(SCRIPT_TYPINGS).toContain('faker: TapaFaker');
    expect(SCRIPT_TYPINGS).toContain('fullName(...args: any[]): any;');
    expect(SCRIPT_TYPINGS).toContain('nationalId(...args: any[]): any;');
    expect(SCRIPT_TYPINGS).toContain('fa: TapaFakerModules');
  });

  it('are valid TypeScript declarations', () => {
    const out = ts.transpileModule(SCRIPT_TYPINGS, {
      reportDiagnostics: true,
      compilerOptions: { target: ts.ScriptTarget.ES2020 },
    });

    expect(out.diagnostics ?? []).toEqual([]);
  });
});
