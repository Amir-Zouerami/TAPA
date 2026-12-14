import type * as Monaco from 'monaco-editor';

import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import {
  findOpenTemplate,
  filterSuggestions,
  collectVariableSuggestions,
} from './variableSuggest';

/** Languages of the request body editors (see BodyTab / GraphQLBodyEditor). */
const BODY_LANGUAGES = ['json', 'xml', 'html', 'plaintext', 'graphql', 'yaml'];

/** `tapa://req/<requestId>/body.json` and the GraphQL editors; scripts are not templated. */
const BODY_MODEL = /^\/([^/]+)\/(body\.|graphql)/;

let registered = false;

/**
 * Completes `{{variable}}` references inside request body editors, with the same
 * names the URL and table inputs offer. Registered once per Monaco instance.
 */
export function registerVariableCompletion(monaco: typeof Monaco): void {
  if (registered) return;

  registered = true;

  monaco.languages.registerCompletionItemProvider(BODY_LANGUAGES, {
    triggerCharacters: ['{'],

    provideCompletionItems(model, position) {
      const match = BODY_MODEL.exec(model.uri.path);

      if (model.uri.authority !== 'req' || !match) return { suggestions: [] };

      const requestId = match[1];
      const line = model.getLineContent(position.lineNumber);
      const caret = position.column - 1;
      const open = findOpenTemplate(line, caret);

      if (!open) return { suggestions: [] };

      const state = useWorkspaceStore.getState();
      const collectionId = state.tabs.find((t) => t.request.id === requestId)
        ?.request.collectionId;
      const all = collectVariableSuggestions(
        state.snapshot?.environments ?? [],
        state.activeEnvId,
        state.snapshot?.collections.find((c) => c.id === collectionId),
      );

      const range = {
        startLineNumber: position.lineNumber,
        endLineNumber: position.lineNumber,
        startColumn: open.start + 1,
        endColumn: position.column,
      };

      return {
        suggestions: filterSuggestions(all, open.prefix, 20).map((item, i) => ({
          label: { label: item.name, description: item.hint ?? item.source },
          kind: monaco.languages.CompletionItemKind.Variable,
          // Add the closing braces only when they are not already there.
          insertText: line.startsWith('}}', caret)
            ? item.name
            : `${item.name}}}`,
          range,
          sortText: String(i).padStart(3, '0'),
          filterText: item.name,
        })),
      };
    },
  });
}
