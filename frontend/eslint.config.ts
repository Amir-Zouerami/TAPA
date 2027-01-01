import tseslint from 'typescript-eslint';
import { defineConfig } from 'eslint/config';
import reactHooks from 'eslint-plugin-react-hooks';
import perfectionist from 'eslint-plugin-perfectionist';

export default defineConfig(
  {
    ignores: [
      'dist/**',
      'bindings/**',
      'node_modules/**',
      'scripts/**',
      'e2e/**',
      'playwright.config.ts',
      'test-results/**',
      'playwright-report/**',
    ],
  },
  ...tseslint.configs.strictTypeChecked,
  reactHooks.configs.flat.recommended,
  {
    languageOptions: {
      parserOptions: {
        projectService: true,
        tsconfigRootDir: import.meta.dirname,
      },
    },
    plugins: {
      perfectionist,
    },
    rules: {
      /* Zero `any` anywhere */
      '@typescript-eslint/no-explicit-any': 'error',
      '@typescript-eslint/no-unsafe-assignment': 'error',
      '@typescript-eslint/no-unsafe-call': 'error',
      '@typescript-eslint/no-unsafe-member-access': 'error',
      '@typescript-eslint/no-unsafe-return': 'error',

      /* Sort imports by line length via Perfectionist */
      'perfectionist/sort-imports': [
        'error',
        {
          type: 'line-length',
          order: 'asc',
          groups: [
            'builtin',
            'external',
            'internal',
            'parent',
            'sibling',
            'index',
            'style',
            'unknown',
          ],
          internalPattern: ['^@/.*'],
        },
      ],
      'perfectionist/sort-named-imports': [
        'error',
        {
          type: 'line-length',
          order: 'asc',
        },
      ],
    },
  },
  {
    /* Feature isolation: features may only import from @/shared or their own slice */
    files: ['src/features/**/*.ts', 'src/features/**/*.tsx'],
    rules: {
      'no-restricted-imports': [
        'error',
        {
          patterns: [
            {
              group: ['@/features/*', '../../*', '../*'],
              message:
                'Features must not cross-import other features. Move shared code to @/shared.',
            },
          ],
        },
      ],
    },
  },
  {
    /* Guard against raw form/interactive elements and hand-copied heights/radii outside src/shared/ui */
    files: ['src/**/*.tsx'],
    ignores: ['src/shared/ui/**', 'src/**/*.test.tsx'],
    rules: {
      'no-restricted-syntax': [
        'error',
        {
          selector: "JSXOpeningElement[name.name='button']",
          message:
            'Use <Button>, <IconButton>, <Chip>, <ActionButton>, <NavItem>, <TreeRow>, <MenuAction> or <Tab> from @/shared/ui instead of a raw <button>.',
        },
        {
          selector: "JSXOpeningElement[name.name='input']",
          message:
            'Use <Input>, <Checkbox>, <NumberInput>, <SecretInput> or <VariableInput> from @/shared/ui instead of a raw <input>.',
        },
        {
          selector: "JSXOpeningElement[name.name='textarea']",
          message:
            'Use <Textarea> from @/shared/ui/Textarea instead of a raw <textarea>.',
        },
        {
          selector: "JSXOpeningElement[name.name='select']",
          message:
            'Use <CustomSelect> from @/shared/ui/CustomSelect instead of a raw <select>.',
        },
        {
          selector: "JSXOpeningElement[name.name='dialog']",
          message:
            'Use <ModalDialog> or <DialogFrame> from @/shared/ui instead of a raw <dialog>.',
        },
        {
          selector: "JSXOpeningElement[name.name='label']",
          message:
            'Use <FieldLabel> from @/shared/ui/Field or <SettingRow> from @/shared/ui/SettingRow instead of a raw <label>.',
        },
        {
          selector: "JSXOpeningElement[name.name='kbd']",
          message: 'Use <Kbd> from @/shared/ui/Kbd instead of a raw <kbd>.',
        },
        {
          selector:
            "JSXOpeningElement[name.name=/^(?:ActionButton|Button|Chip|IconButton|NavItem|TreeRow|MenuAction|Tab|a|input|select|textarea)$/] JSXAttribute[name.name='className'] Literal[value=/(?:^|\\s)(?:rounded-\\[[0-9]+px\\]|h-\\[(?:30|38)px\\]|h-9|h-8)(?:\\s|\\$|$)/]",
          message:
            'Use the shared height/radius variants in @/shared/ui (Button, Input, CustomSelect) instead of hand-copied height or radius classes.',
        },
        {
          selector:
            "JSXOpeningElement[name.name=/^(?:ActionButton|Button|Chip|IconButton|NavItem|TreeRow|MenuAction|Tab|a|input|select|textarea)$/] JSXAttribute[name.name='className'] TemplateElement[value.raw=/(?:^|\\s)(?:rounded-\\[[0-9]+px\\]|h-\\[(?:30|38)px\\]|h-9|h-8)(?:\\s|\\$|$)/]",
          message:
            'Use the shared height/radius variants in @/shared/ui (Button, Input, CustomSelect) instead of hand-copied height or radius classes.',
        },
      ],
    },
  },
);
