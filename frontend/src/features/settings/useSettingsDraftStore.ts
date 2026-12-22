import { create } from 'zustand';

import type { UserSettings } from '@/shared/types/domain';

interface SettingsDraftState {
  /** Only the fields the user touched, so external changes still flow in. */
  edits: Partial<UserSettings>;
  byobToken: string;
  clearByobToken: boolean;
  byobPassphrase: string;
  clearByobPassphrase: boolean;
  patch: (edits: Partial<UserSettings>) => void;
  setByobToken: (value: string) => void;
  toggleClearByobToken: () => void;
  setByobPassphrase: (value: string) => void;
  toggleClearByobPassphrase: () => void;
  reset: () => void;
}

const EMPTY = {
  edits: {},
  byobToken: '',
  clearByobToken: false,
  byobPassphrase: '',
  clearByobPassphrase: false,
};

/**
 * Module-level draft for the settings form so typed values (including BYOB
 * secrets) survive navigation and external settings refreshes.
 */
export const useSettingsDraftStore = create<SettingsDraftState>((set) => ({
  ...EMPTY,

  patch: (edits) => {
    set((s) => ({ edits: { ...s.edits, ...edits } }));
  },

  setByobToken: (byobToken) => {
    set((s) => ({
      byobToken,
      clearByobToken: byobToken ? false : s.clearByobToken,
    }));
  },

  toggleClearByobToken: () => {
    set((s) => ({ byobToken: '', clearByobToken: !s.clearByobToken }));
  },

  setByobPassphrase: (byobPassphrase) => {
    set((s) => ({
      byobPassphrase,
      clearByobPassphrase: byobPassphrase ? false : s.clearByobPassphrase,
    }));
  },

  toggleClearByobPassphrase: () => {
    set((s) => ({
      byobPassphrase: '',
      clearByobPassphrase: !s.clearByobPassphrase,
    }));
  },

  reset: () => {
    set(EMPTY);
  },
}));
