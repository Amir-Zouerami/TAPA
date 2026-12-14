import type { ThemeRegistrationRaw } from 'shiki/core';

/**
 * The editor and code colours of Campfire Lantern, as Shiki/TextMate themes. They use the same
 * syntax colours as the rest of the app (`--cl-syn-*` and the method colours), so code in the
 * editors, the response viewer and the generated snippets looks like the mockup. The editor
 * background is transparent: code sits on whatever surface the app draws, in every mode.
 */
interface Palette {
  fg: string;
  muted: string;
  keyword: string;
  string: string;
  number: string;
  constant: string;
  fn: string;
  key: string;
  type: string;
  tag: string;
  accent: string;
  invalid: string;
  lineNumber: string;
  activeLineNumber: string;
  /** Overlay colours (with alpha) for selection and the current line. */
  selection: string;
  lineHighlight: string;
  guide: string;
}

export const DARK: Palette = {
  fg: '#f3f4f6',
  muted: '#8b93a1',
  keyword: '#c4b5fd',
  string: '#5eead4',
  number: '#fb923c',
  constant: '#fda4af',
  fn: '#93c5fd',
  key: '#60a5fa',
  type: '#fdba74',
  tag: '#fda4af',
  accent: '#60a5fa',
  invalid: '#fda4af',
  lineNumber: '#5b6270',
  activeLineNumber: '#9ca3af',
  selection: '#60a5fa38',
  lineHighlight: '#ffffff0a',
  guide: '#2a2b30',
};

export const LIGHT: Palette = {
  fg: '#14192b',
  muted: '#667085',
  keyword: '#6b3fe0',
  string: '#0b7a6c',
  number: '#b34a07',
  constant: '#b3204f',
  fn: '#2349b8',
  key: '#2f5fe6',
  type: '#b4570f',
  tag: '#b3204f',
  accent: '#2f5fe6',
  invalid: '#b3204f',
  lineNumber: '#98a1b3',
  activeLineNumber: '#586079',
  selection: '#2f5fe62e',
  lineHighlight: '#14192b08',
  guide: '#e3e6ee',
};

function build(name: string, type: 'dark' | 'light', p: Palette): ThemeRegistrationRaw {
  return {
    name,
    type,
    colors: {
      'editor.background': '#00000000',
      'editor.foreground': p.fg,
      'editorGutter.background': '#00000000',
      'editorLineNumber.foreground': p.lineNumber,
      'editorLineNumber.activeForeground': p.activeLineNumber,
      'editor.lineHighlightBackground': p.lineHighlight,
      'editor.lineHighlightBorder': '#00000000',
      'editor.selectionBackground': p.selection,
      'editor.inactiveSelectionBackground': p.selection,
      'editorCursor.foreground': p.accent,
      'editorIndentGuide.background1': p.guide,
      'editorIndentGuide.activeBackground1': p.lineNumber,
      'editorWhitespace.foreground': p.guide,
      'editorBracketMatch.background': p.selection,
      'editorBracketMatch.border': '#00000000',
      // Bracket pairs keep the punctuation colour instead of Monaco's rainbow.
      'editorBracketHighlight.foreground1': p.muted,
      'editorBracketHighlight.foreground2': p.muted,
      'editorBracketHighlight.foreground3': p.muted,
      'editorBracketHighlight.foreground4': p.muted,
      'editorBracketHighlight.foreground5': p.muted,
      'editorBracketHighlight.foreground6': p.muted,
      'editorBracketHighlight.unexpectedBracket.foreground': p.invalid,
      'scrollbarSlider.background': `${p.lineNumber}44`,
      'scrollbarSlider.hoverBackground': `${p.lineNumber}77`,
    },
    settings: [
      { settings: { foreground: p.fg } },
      { scope: ['comment', 'punctuation.definition.comment'], settings: { foreground: p.muted, fontStyle: 'italic' } },
      { scope: ['keyword', 'keyword.control', 'storage', 'storage.type', 'storage.modifier'], settings: { foreground: p.keyword } },
      { scope: ['keyword.operator', 'punctuation', 'meta.brace', 'punctuation.separator', 'punctuation.terminator'], settings: { foreground: p.muted } },
      { scope: ['string', 'string.quoted', 'punctuation.definition.string', 'string.template'], settings: { foreground: p.string } },
      { scope: ['string.regexp', 'constant.character.escape'], settings: { foreground: p.string } },
      { scope: ['constant.numeric', 'constant.numeric.decimal', 'constant.numeric.integer', 'constant.numeric.float'], settings: { foreground: p.number } },
      { scope: ['constant.language', 'constant.language.boolean', 'constant.language.null', 'constant.language.undefined', 'constant.other'], settings: { foreground: p.constant } },
      { scope: ['support.type.property-name', 'meta.object-literal.key', 'entity.name.tag.yaml', 'variable.object.property', 'meta.property-name'], settings: { foreground: p.key } },
      { scope: ['entity.name.function', 'support.function', 'meta.function-call', 'variable.function'], settings: { foreground: p.fn } },
      { scope: ['entity.name.type', 'entity.name.class', 'support.class', 'support.type', 'entity.other.inherited-class'], settings: { foreground: p.type } },
      { scope: ['entity.name.tag', 'meta.tag', 'punctuation.definition.tag'], settings: { foreground: p.tag } },
      { scope: ['entity.other.attribute-name'], settings: { foreground: p.type } },
      { scope: ['variable', 'variable.other', 'variable.parameter', 'meta.definition.variable'], settings: { foreground: p.fg } },
      { scope: ['variable.language', 'support.variable'], settings: { foreground: p.constant } },
      { scope: ['markup.heading', 'markup.bold'], settings: { foreground: p.key, fontStyle: 'bold' } },
      { scope: ['markup.italic'], settings: { fontStyle: 'italic' } },
      { scope: ['invalid', 'invalid.illegal'], settings: { foreground: p.invalid } },
      // Names used by Monaco's own tokenizers (JSON, and any language Shiki does not cover).
      { scope: ['string.key.json'], settings: { foreground: p.key } },
      { scope: ['keyword.json'], settings: { foreground: p.constant } },
      { scope: ['string.value.json'], settings: { foreground: p.string } },
      { scope: ['number', 'number.json', 'number.float', 'number.hex'], settings: { foreground: p.number } },
      { scope: ['delimiter', 'delimiter.bracket'], settings: { foreground: p.muted } },
      { scope: ['regexp'], settings: { foreground: p.string } },
      { scope: ['tag'], settings: { foreground: p.tag } },
      { scope: ['attribute.name'], settings: { foreground: p.type } },
      { scope: ['attribute.value'], settings: { foreground: p.string } },
      { scope: ['type.identifier', 'type'], settings: { foreground: p.type } },
    ],
  };
}

export const lanternDark = build('lantern-dark', 'dark', DARK);
export const lanternLight = build('lantern-light', 'light', LIGHT);
