import { create } from 'zustand';

export type ResponseTab =
  'body' | 'waterfall' | 'headers' | 'audit' | 'tests' | 'examples';

export type BodyViewMode =
  'pretty' | 'raw' | 'tree' | 'visual' | 'hex' | 'preview';

export interface JqOutcome {
  executedAt: string;
  body: string | null;
  err: string | null;
}

export interface InspectorUiState {
  tab: ResponseTab;
  bodyMode: BodyViewMode;
  jqExpr: string;
  jq: JqOutcome | null;
  /** A filter has been run for this request, so a new response gets it applied automatically. */
  jqRan: boolean;
}

export const DEFAULT_INSPECTOR_UI: InspectorUiState = {
  tab: 'body',
  bodyMode: 'pretty',
  jqExpr: '',
  jq: null,
  jqRan: false,
};

interface InspectorUiStore {
  byTab: Record<string, InspectorUiState>;
  patch: (tabId: string, partial: Partial<InspectorUiState>) => void;
}

/**
 * Response inspector view state keyed by request tab. Keeping it outside the
 * component means switching request tabs does not reset the selected sub-tab,
 * view mode or jq expression.
 */
export const useInspectorUi = create<InspectorUiStore>((set) => ({
  byTab: {},
  patch: (tabId, partial) => {
    set((state) => ({
      byTab: {
        ...state.byTab,
        [tabId]: {
          ...(state.byTab[tabId] ?? DEFAULT_INSPECTOR_UI),
          ...partial,
        },
      },
    }));
  },
}));

/** Reads one tab's inspector state, falling back to defaults. */
export function useInspectorTabUi(tabId: string): InspectorUiState {
  return useInspectorUi((s) => s.byTab[tabId] ?? DEFAULT_INSPECTOR_UI);
}
