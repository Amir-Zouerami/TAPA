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
