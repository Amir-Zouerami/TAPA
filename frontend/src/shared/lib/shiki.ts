import langGo from 'shiki/langs/go.mjs';
import langXml from 'shiki/langs/xml.mjs';
import langJson from 'shiki/langs/json.mjs';
import langHtml from 'shiki/langs/html.mjs';
import langYaml from 'shiki/langs/yaml.mjs';
import langBash from 'shiki/langs/bash.mjs';
import langRust from 'shiki/langs/rust.mjs';
import langJs from 'shiki/langs/javascript.mjs';
import langTs from 'shiki/langs/typescript.mjs';
import langPython from 'shiki/langs/python.mjs';
import langCsharp from 'shiki/langs/csharp.mjs';
import { createJavaScriptRegexEngine } from 'shiki/engine/javascript';
import { type HighlighterCore, createHighlighterCore } from 'shiki/core';

import { lanternDark, lanternLight } from '@/shared/lib/lanternThemes';

export type TapaCodeTheme = 'lantern-dark' | 'lantern-light';
export type TapaCodeLang =
  | 'json'
  | 'xml'
  | 'html'
  | 'yaml'
  | 'bash'
  | 'javascript'
  | 'typescript'
  | 'go'
  | 'csharp'
  | 'python'
  | 'rust';

let highlighterPromise: Promise<HighlighterCore> | null = null;

/**
 * Lazily initializes a single shared Shiki highlighter using the pure-JS RegExp
 * engine and Campfire Lantern themes so read-only response views and Monaco
 * stay visually identical without WASM startup overhead.
 */
export function getShikiHighlighter(): Promise<HighlighterCore> {
  if (!highlighterPromise) {
    highlighterPromise = createHighlighterCore({
      themes: [lanternDark, lanternLight],
      langs: [
        langJson,
        langXml,
        langHtml,
        langYaml,
        langBash,
        langJs,
        langTs,
        langGo,
        langCsharp,
        langPython,
        langRust,
      ],
      engine: createJavaScriptRegexEngine(),
    }).catch((err: unknown) => {
      highlighterPromise = null;
      throw err;
    });
  }

  return highlighterPromise;
}

/**
 * A line or two per language. Highlighting it once makes Shiki compile that
 * language's grammar, which is the slow part of the first real highlight.
 */
const WARM_UP_SAMPLES: Record<TapaCodeLang, string> = {
  json: '{"id": 1, "name": "tapa", "ok": true, "tags": [null, 2.5]}',
  xml: '<?xml version="1.0"?><root a="1"><item>text</item></root>',
  html: '<!doctype html><html><body><p class="x">hi</p></body></html>',
  yaml: 'name: tapa\nitems:\n  - 1\n  - two\n',
  bash: "curl -X POST 'https://example.com' -H 'A: b' -d '{}'",
  javascript:
    "fetch('https://example.com', { method: 'POST', headers: { a: 'b' } }).then((r) => r.json());",
  typescript: 'const n: number = 1;\nfunction f(a: string): void {}',
  go: 'package main\nfunc main() { client := &http.Client{} }',
  csharp: 'var client = new HttpClient();\nawait client.GetAsync("x");',
  python: 'import requests\nr = requests.get("https://example.com")',
  rust: 'fn main() { let c = reqwest::Client::new(); }',
};

export const WARM_UP_LANGS = Object.keys(WARM_UP_SAMPLES) as TapaCodeLang[];

/** Creates the highlighter (once) and compiles one language's grammar. */
export async function warmUpLanguage(lang: TapaCodeLang): Promise<void> {
  const highlighter = await getShikiHighlighter();

  highlighter.codeToHtml(WARM_UP_SAMPLES[lang], {
    lang,
    theme: 'lantern-dark',
  });
}
