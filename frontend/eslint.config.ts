import tseslint from "typescript-eslint";
import { defineConfig } from "eslint/config";
import reactHooks from "eslint-plugin-react-hooks";
import perfectionist from "eslint-plugin-perfectionist";

export default defineConfig(
  {
    ignores: [
      "dist/**",
      "bindings/**",
      "node_modules/**",
      "scripts/**",
      "e2e/**",
      "playwright.config.ts",
      "test-results/**",
      "playwright-report/**",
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
      "@typescript-eslint/no-explicit-any": "error",
      "@typescript-eslint/no-unsafe-assignment": "error",
      "@typescript-eslint/no-unsafe-call": "error",
      "@typescript-eslint/no-unsafe-member-access": "error",
      "@typescript-eslint/no-unsafe-return": "error",

      /* Sort imports by line length via Perfectionist */
      "perfectionist/sort-imports": [
        "error",
        {
          type: "line-length",
          order: "asc",
          groups: [
            "builtin",
            "external",
            "internal",
            "parent",
            "sibling",
            "index",
            "style",
            "unknown",
          ],
          internalPattern: ["^@/.*"],
        },
      ],
      "perfectionist/sort-named-imports": [
        "error",
        {
          type: "line-length",
          order: "asc",
        },
      ],
    },
  },
  {
    /* Feature isolation: features may only import from @/shared or their own slice */
    files: ["src/features/**/*.ts", "src/features/**/*.tsx"],
    rules: {
      "no-restricted-imports": [
        "error",
        {
          patterns: [
            {
              group: ["@/features/*", "../../*", "../*"],
              message:
                "Features must not cross-import other features. Move shared code to @/shared.",
            },
          ],
        },
      ],
    },
  },
);
