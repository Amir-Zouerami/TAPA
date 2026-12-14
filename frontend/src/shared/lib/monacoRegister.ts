import type * as Monaco from 'monaco-editor';
import type { HighlighterCore } from 'shiki/core';

import { lanternDark, lanternLight } from './lanternThemes';
import { pickScope, ruleScopes, toMonacoTheme } from './monacoLantern';

const THEMES = [lanternDark, lanternLight];
const MAX_LINE = 20000;
const TIME_LIMIT_MS = 500;

class State implements Monaco.languages.IState {
  constructor(readonly ruleStack: unknown) {}

  clone(): State {
    return new State(this.ruleStack);
  }

  equals(other: Monaco.languages.IState): boolean {
    return other instanceof State && other.ruleStack === this.ruleStack;
  }
}

/**
 * Defines the Lantern themes. They only need the theme data, not Shiki, so this runs when the
 * editor module loads and an editor never starts on Monaco's default theme.
 */
export function defineLanternThemes(monaco: typeof Monaco): void {
  for (const theme of THEMES) {
    monaco.editor.defineTheme(theme.name ?? '', toMonacoTheme(theme));
  }
}

/**
 * Colours every language Shiki loaded with the Lantern themes, in Monaco. Safe to call once; it
 * replaces Monaco's own tokenizers for those languages so editors and read-only views agree.
 */
export function registerLanternHighlighting(
  highlighter: HighlighterCore,
  monaco: typeof Monaco,
): void {
  const known = ruleScopes(lanternDark);
  const monacoLanguages = new Set(monaco.languages.getLanguages().map((l) => l.id));

  const register = (language: string) => {
    if (!monacoLanguages.has(language)) return;

    const provider: Monaco.languages.TokensProvider = {
      getInitialState: () => new State(null),
      tokenize(line, state) {
        const previous = state instanceof State ? state.ruleStack : null;

        if (line.length >= MAX_LINE) {
          return { endState: state, tokens: [{ startIndex: 0, scopes: '' }] };
        }

        const result = highlighter
          .getLanguage(language)
          .tokenizeLine(line, previous as never, TIME_LIMIT_MS);

        return {
          endState: new State(result.ruleStack),
          tokens: result.tokens.map((t) => ({
            startIndex: t.startIndex,
            scopes: pickScope(t.scopes, known),
          })),
        };
      },
    };

    // Monaco's own tokenizer for the language is created lazily and would replace ours when it
    // arrives. Registering a factory disposes that pending one; setTokensProvider takes over any
    // that already finished.
    monaco.languages.registerTokensProviderFactory(language, { create: () => provider });
    monaco.languages.setTokensProvider(language, provider);
  };

  highlighter.getLoadedLanguages().forEach(register);

  // Monaco names some languages differently from the grammar ids.
  if (highlighter.getLoadedLanguages().includes('bash')) register('shell');
}
