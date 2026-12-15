import { lazy, Suspense } from 'react';

import type { CodeEditorProps } from '@/shared/ui/CodeEditor';

const MonacoCodeEditor = lazy(() => import('@/shared/ui/CodeEditor'));

/**
 * Code-split wrapper around Monaco so cold launch does not parse/execute editor chunks
 * until a Body or Scripts tab actually mounts an editor.
 */
export function LazyCodeEditor(props: CodeEditorProps) {
  return (
    <Suspense
      fallback={
        <div className="flex h-full items-center justify-center bg-canvas font-mono text-xs text-subtle">
          Loading editor...
        </div>
      }
    >
      <MonacoCodeEditor {...props} />
    </Suspense>
  );
}
