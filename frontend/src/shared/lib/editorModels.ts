type ModelDisposer = (requestId: string) => void;

let registeredDisposer: ModelDisposer | null = null;

/**
 * Allows the lazy-loaded Monaco editor chunk to register its model cleanup hook
 * without forcing the main application bundle to import `monaco-editor` eagerly.
 */
export function registerEditorModelDisposer(fn: ModelDisposer): void {
  registeredDisposer = fn;
}

/**
 * Disposes any cached Monaco text models belonging to a closed request tab.
 * Deferred one task so React has already re-rendered away from the closed tab;
 * disposing synchronously would pull the model out from under a still-mounted
 * pooled editor for a frame.
 */
export function disposeEditorModelsForRequest(requestId: string): void {
  setTimeout(() => {
    registeredDisposer?.(requestId);
  }, 0);
}
