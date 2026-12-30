# Shared UI Primitives

All reusable UI components live in `frontend/src/shared/ui/`. Feature code under `src/features/` and `src/app/` uses these primitives rather than raw `<button>`, `<input>`, `<textarea>`, `<select>`, `<dialog>`, `<label>`, or `<kbd>` elements or hand-copied height/radius classes.

## Adding UI

1. Check this directory for an existing primitive before adding markup.
2. Add a new variant on the owning primitive instead of overriding height, radius, padding, or colours with ad-hoc `className` strings.
3. ESLint (`eslint.config.ts`) blocks raw form/interactive elements and hand-copied heights/radii (`rounded-[Npx]`, `h-[30px]`, `h-[38px]`, `h-8`, `h-9`) outside `src/shared/ui/**`.
4. After changing UI or shared primitives, run:
   - `npx tsc --noEmit`
   - `npx eslint src`
   - `npx vitest run`
   - `npm run knip`
   - `npm run visual:check` (compares rendered dark/light screenshots against `frontend/visual/baselines/`)
   - `npm run dom:check` (compares DOM and computed-style snapshots against `frontend/visual/dom-baselines/`)

Never overwrite existing pixel or DOM baselines to silence a diff.

---

## Core Controls

### `Button`, `IconButton`, `Chip`, `ActionButton` (`Button.tsx`)

- **`Button`**: props `variant?: 'primary' | 'secondary' | 'danger' | 'ghost'`, `size?: 'md' | 'sm'` (`38px` / `30px`), `loading?: boolean`, `leadingIcon?: ReactNode`.
  - Use `primary` for the main action, `secondary` for neutral actions, `danger` for destructive actions, `ghost` for low-emphasis actions.
  - `<Button variant="primary" size="md">Save</Button>`
- **`IconButton`**: requires `aria-label`, `size?: 'md' | 'sm'` (`38x38` / `30x30`), ghost look.
  - `<IconButton aria-label="Close" size="sm"><X className="h-4 w-4" /></IconButton>`
- **`Chip`**: pill toggle with `pressed: boolean` and optional `outlined?: boolean`. Uses `aria-selected` automatically when `role="tab"`.
  - `<Chip pressed={active} onClick={() => setActive(true)}>Builder</Chip>`
- **`ActionButton`**: exact-layout button primitive for inline links, window controls, and realtime toolbar actions (`tone?: 'primary' | 'danger' | 'secondary'` maps to `REALTIME_BUTTON_CLASS`).
  - `<ActionButton tone="primary" onClick={start}>Start</ActionButton>`
- Also exports `buttonClassName(variant, size, extra)` for non-button elements such as a `<label>` wrapping a file input.

### `Input` (`Input.tsx`) & `fieldStyles.ts`

- Props: native input props + `variant?: 'field' | 'workbench' | 'compact' | 'control' | 'bare'`, `mono?: boolean`.
- `field` = 38px dialog/settings input; `workbench` = compact request-pane input; `compact` = realtime panel input; `control` = filter bar control; `bare` = unstyled input for custom containers.
- Exports `inputClassName(variant, mono)` for `NumberInput`, `SecretInput`, and `VariableInput`.
- `<Input type="text" placeholder="Name" />`

### `Textarea` (`Textarea.tsx`)

- Props: native textarea props + `variant?: 'integration' | 'compact' | 'workbench' | 'env'`.
- `<Textarea variant="compact" rows={2} value={text} onChange={onChange} />`

### `Checkbox` (`Checkbox.tsx`)

- Props: native input props + `variant?: 'default' | 'sized' | 'native'`.
- `<Checkbox checked={on} onChange={(e) => setOn(e.target.checked)} />`

### `CustomSelect` (`CustomSelect.tsx`)

- Keyboard-driven accessible dropdown replacing native `<select>`.
- Props: `value`, `options`, `onChange`, `ariaLabel`, optional `className`, `menuMinWidth`, `disabled`.
- `<CustomSelect ariaLabel="Mode" value={mode} options={opts} onChange={setMode} />`

### `NumberInput` (`NumberInput.tsx`)

- Committing integer input with `min`, `max`, `value`, `onCommit`, `label`, and `className` (usually `inputClassName('field', true)` or `inputClassName('compact')`).

### `SecretInput` (`SecretInput.tsx`)

- Password input with show/hide toggle. Props: `value`, `onChange`, `ariaLabel`, `placeholder`, `className`, `inputClassName`.

### `Switch` & `SwitchRow` (`Switch.tsx`)

- Accessible toggle switch and labelled settings row.

### `VariableInput` (`VariableInput.tsx`) & `VariableHoverPopover` (`VariableHoverPopover.tsx`)

- Text input with `{{variable}}` autocomplete and inline value hover/edit popover. Keeps a raw `<input>` internally because its ref calls `setSelectionRange` and reads `selectionStart` for caret placement.

---

## Forms & Layout

### `FieldLabel`, `FieldHint`, `FieldError` (`Field.tsx`)

- **`FieldLabel`**: props `variant?: 'settings' | 'heading' | 'stack' | 'stackTight' | 'inline' | 'inlineXs' | 'inlineTightXs' | 'raw'` plus native `<label>` attributes.
  - `settings` / `heading` style standalone label text; `stack` / `stackTight` wrap stacked control + label; `inline*` wrap checkbox/number rows; `raw` passes custom layout classes through unchanged.
- **`FieldHint`**: muted helper text beneath a field.
- **`FieldError`**: `role="alert"` validation message.

### `SettingRow` (`SettingRow.tsx`)

- Stacked label + control + optional hint row for Settings and Variables forms (`label`, `hint`, `children`, `className`).

### `SectionCard` (`SectionCard.tsx`)

- Props: `as?: 'div' | 'section'`, `variant?: 'default' | 'padded' | 'flat'`, `className`. Exports `sectionCardClassName()`.

### `Toolbar` (`Toolbar.tsx`)

- Horizontal `role="toolbar"` row with `ariaLabel` and `className`.

### `Tabs` (`Tabs.tsx`)

- **`TabList`**: `role="tablist"` with `variant?: 'underline' | 'realtime' | 'chips' | 'segmented'`.
- **`Tab`**: `role="tab"` button with `selected: boolean` and `variant?: 'underline' | 'realtime'`.

### `NavItem` (`NavItem.tsx`) & `TreeRow` (`TreeRow.tsx`)

- **`NavItem`**: sidebar/section navigation button (`variant?: 'raw' | 'sidebar'`, `active?: boolean`).
- **`TreeRow`**: interactive button for collections, folders, and environments tree rows (`selected?: boolean`).

---

## Dialogs & Menus

### `ModalDialog` (`ModalDialog.tsx`)

- Native `<dialog>` wrapper providing focus trapping, Escape handling, and backdrop click dismissal.

### `DialogFrame`, `DialogHeader`, `DialogBody`, `DialogFooter` (`DialogFrame.tsx`)

- **`DialogFrame`**: composes `ModalDialog` with fixed header, optional subheader, scrollable body, and optional footer.
- **`DialogHeader` / `DialogBody` / `DialogFooter`**: reusable inner layout slots also used inside custom overlays (`WorkspaceDialog`, `ExportEnvDialog`, `ShortcutsDialog`, `ConfirmDialog`).

### `ConfirmDialog` (`ConfirmDialog.tsx`)

- Keyboard-accessible confirmation modal focusing Cancel first, with arrow-key movement and `tone?: 'default' | 'warn' | 'danger'`.

### `MenuSurface`, `MenuItem`, `MenuAction` (`MenuSurface.tsx`)

- **`MenuSurface`**: floating portal menu with explicit `width` and `zIndexClass`.
- **`MenuItem`**: row item used by `MenuSurface`.
- **`MenuAction`**: button wrapper for `.cl-menu-item` dropdown rows.
- Also exports `PALETTE_ITEM_CLASS` and `PALETTE_REQUEST_ITEM_CLASS` for cmdk rows.

### `RowMenu` (`RowMenu.tsx`) & `ContextMenu` (`ContextMenu.tsx`)

- Ready-to-use floating menus built on `MenuSurface`.

---

## Feedback, Badges & Display

### `Badge` (`Badge.tsx`)

- Props: `variant?: 'deprecated' | 'pill' | 'statusPill' | 'tag' | 'warnTag'`, optional `title`, `className`.

### `MethodBadge` (`MethodBadge.tsx`)

- HTTP method tag with colour coding and optional `compact` sizing.

### `Banner` (`Banner.tsx`)

- Inline notice bar with `tone` and `density?: 'compact' | 'compactLg' | 'padded' | 'panel'`.

### `EmptyState` (`EmptyState.tsx`)

- Props: `variant?: 'inline' | 'inlineMuted' | 'prose' | 'caption' | 'centered' | 'centeredSm' | 'centeredRow' | 'centeredStack'`.

### `Kbd` (`Kbd.tsx`)

- Keyboard shortcut keycap with `variant?: 'default' | 'inverse' | 'inverseCompact'`.

### `Skeleton` (`Skeleton.tsx`) & `ErrorBoundary` (`ErrorBoundary.tsx`)

- Loading placeholder and top-level React error boundary.

### `toneStyles.ts` & `focusRing.ts`

- Shared `Tone`, `toneText`, `toneBox`, `statusToneClass`, and `FOCUS_RING` constants.

### Specialized Viewers & Branding

- `AssertionList.tsx` — test assertion pass/fail list with diffs.
- `CodeEditor.tsx` / `LazyCodeEditor.tsx` — Monaco editor wrapper.
- `CodeHighlight.tsx` — Shiki-highlighted code block.
- `JsonTreeView.tsx` — virtualized JSON tree viewer.
- `JsonVisualizer.tsx` — interactive JSON visualizer.
- `KeyValueTable.tsx` — toggleable key/value table with optional keychain masking.
- `TapaLogo.tsx` & `TappyMascot.tsx` — brand mark and loading mascot.
