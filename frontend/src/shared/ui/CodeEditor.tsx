import * as monaco from 'monaco-editor';
import { useRef, useEffect } from 'react';
import Editor, { loader } from '@monaco-editor/react';
import EditorWorker from 'monaco-editor/editor/editor.worker.js?worker';
import JsonWorker from 'monaco-editor/language/json/json.worker.js?worker';
import HtmlWorker from 'monaco-editor/language/html/html.worker.js?worker';
import TsWorker from 'monaco-editor/language/typescript/ts.worker.js?worker';

import { SCRIPT_TYPINGS } from '@/shared/lib/scriptTypings';
import { registerEditorModelDisposer } from '@/shared/lib/editorModels';
import { registerVariableCompletion } from '@/shared/lib/monacoVariables';
import { type TapaCodeTheme, getShikiHighlighter } from '@/shared/lib/shiki';
import {
  getResponseBodyType,
  subscribeResponseBodyType,
} from '@/shared/lib/responseTypes';
import {
  defineLanternThemes,
  registerLanternHighlighting,
} from '@/shared/lib/monacoRegister';

interface GlobalWithMonacoEnv {
  MonacoEnvironment?: {
    getWorker: (_workerId: string, label: string) => Worker;
  };
}

const globalEnv = globalThis as GlobalWithMonacoEnv;
if (typeof Worker !== 'undefined' && !globalEnv.MonacoEnvironment) {
  globalEnv.MonacoEnvironment = {
    getWorker(_workerId: string, label: string) {
      if (label === 'json') {
        return new JsonWorker();
      }

      if (label === 'html' || label === 'handlebars' || label === 'razor') {
        return new HtmlWorker();
      }

      if (label === 'typescript' || label === 'javascript') {
        return new TsWorker();
      }

      return new EditorWorker();
    },
  };
}

/* Bundle Monaco inside the lazy-loaded editor chunk so cold launch stays fast and offline-capable. */
loader.config({ monaco });
defineLanternThemes(monaco);
registerVariableCompletion(monaco);
monaco.typescript.javascriptDefaults.addExtraLib(
  SCRIPT_TYPINGS,
  'tapa://typings/tapa-script-api.d.ts',
);

// The type of Tapa.response.json() follows the request being edited (see responseTypes.ts).
let responseBodyLib = monaco.typescript.javascriptDefaults.addExtraLib(
  getResponseBodyType(),
  'tapa://typings/response-body.d.ts',
);
subscribeResponseBodyType((text) => {
  responseBodyLib.dispose();
  responseBodyLib = monaco.typescript.javascriptDefaults.addExtraLib(
    text,
    'tapa://typings/response-body.d.ts',
  );
});
registerEditorModelDisposer((requestId: string) => {
  const needle = `tapa://req/${requestId}/`;
  for (const model of monaco.editor.getModels()) {
    if (model.uri.toString().includes(needle)) {
      model.dispose();
    }
  }
});

export interface CodeEditorProps {
  value: string;
  language: string;
  theme: TapaCodeTheme;
  fontSize?: number;
  readOnly?: boolean;
  path?: string;
  onChange?: (next: string) => void;
}

/** One registration for every editor, however many mount at once. */
let registration: Promise<void> | null = null;

/**
 * Pooled Monaco editor wrapper that swaps models via `path` instead of mounting
 * separate editor instances per tab, keeping WebView memory and mount latency low.
 */
function CodeEditor({
  value,
  language,
  theme,
  fontSize = 13,
  readOnly = false,
  path = 'inmemory://tapa/request-body.json',
  onChange,
}: CodeEditorProps) {
  const mountedRef = useRef(false);
  const latestThemeRef = useRef(theme);

  useEffect(() => {
    latestThemeRef.current = theme;
    if (mountedRef.current) {
      monaco.editor.setTheme(theme);
    }
  }, [theme]);

  const handleMount = () => {
    mountedRef.current = true;

    registration ??= getShikiHighlighter()
      .then((highlighter) => {
        registerLanternHighlighting(highlighter, monaco);
      })
      .catch(() => {
        registration = null; // try again on the next mount
      });

    void registration.then(() => {
      monaco.editor.setTheme(latestThemeRef.current);
    });
  };

  return (
    <Editor
      height="100%"
      path={path}
      language={language}
      value={value}
      theme={theme}
      keepCurrentModel
      onMount={handleMount}
      onChange={(next) => {
        if (onChange) {
          onChange(next ?? '');
        }
      }}
      options={{
        readOnly,
        fontSize,
        fontFamily: 'var(--cl-font-mono)',
        minimap: { enabled: false },
        scrollBeyondLastLine: false,
        automaticLayout: true,
        tabSize: 2,
        // Bracket colours would override the Lantern punctuation colour.
        bracketPairColorization: { enabled: false },
        padding: { top: 12, bottom: 12 },
      }}
    />
  );
}
export default CodeEditor;
