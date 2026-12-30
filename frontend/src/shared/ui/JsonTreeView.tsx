import { useRef, useMemo, useState } from 'react';
import { useVirtualizer } from '@tanstack/react-virtual';
import { Copy, ChevronDown, ChevronRight } from 'lucide-react';

import { copyTextToClipboard } from '@/shared/lib/clipboard';
import type { LosslessJson } from '@/shared/lib/jsonLossless';
import { isRawNumber, parseJsonLossless } from '@/shared/lib/jsonLossless';
import { pointerSegment, displaySegment } from '@/shared/lib/jsonTreePaths';

type Scalar = string | number | boolean | null | { readonly raw: string };

interface FlatTreeNode {
  /** Collision-free identity (JSON Pointer) used for React keys and expansion. */
  key: string;
  /** JSONPath-style accessor shown to and copied by the user. */
  path: string;
  label?: string;
  depth: number;
  scalarValue?: Scalar;
  isContainer: boolean;
  isArray: boolean;
  childCount: number;
  isExpanded: boolean;
}

type ChildEntry = readonly [key: string, value: LosslessJson];

function isContainer(
  value: LosslessJson,
): value is LosslessJson[] | { [key: string]: LosslessJson } {
  return typeof value === 'object' && value !== null && !isRawNumber(value);
}

function childEntries(
  value: LosslessJson[] | { [key: string]: LosslessJson },
): ChildEntry[] {
  return Array.isArray(value)
    ? value.map((v, i) => [String(i), v] as const)
    : Object.entries(value);
}

function buildInitialExpanded(root: LosslessJson): Set<string> {
  const expanded = new Set<string>(['']);

  if (!isContainer(root)) return expanded;

  for (const [k, v] of childEntries(root)) {
    if (isContainer(v)) expanded.add(`/${pointerSegment(k)}`);
  }

  return expanded;
}

function flattenJsonTree(
  value: LosslessJson,
  expandedKeys: Set<string>,
  node: { key: string; path: string; depth: number; label?: string },
  out: FlatTreeNode[],
): void {
  if (!isContainer(value)) {
    out.push({
      ...node,
      scalarValue: value,
      isContainer: false,
      isArray: false,
      childCount: 0,
      isExpanded: false,
    });

    return;
  }

  const entries = childEntries(value);
  const isArray = Array.isArray(value);
  const isExpanded = expandedKeys.has(node.key);

  out.push({
    ...node,
    isContainer: true,
    isArray,
    childCount: entries.length,
    isExpanded,
  });

  if (!isExpanded) return;

  for (const [k, v] of entries) {
    flattenJsonTree(
      v,
      expandedKeys,
      {
        key: `${node.key}/${pointerSegment(k)}`,
        path: displaySegment(node.path, k, isArray),
        depth: node.depth + 1,
        label: isArray ? `[${k}]` : k,
      },
      out,
    );
  }
}

function scalarText(val: Scalar): string {
  if (isRawNumber(val)) return val.raw;

  return typeof val === 'string' ? `"${val}"` : String(val);
}

function scalarTone(val: Scalar): string {
  if (val === null) return 'text-subtle';
  if (typeof val === 'string') return 'text-teal-ink';
  if (typeof val === 'boolean') return 'text-blue-ink';

  return 'text-flame-ink';
}

/** Longer values are left off the row's data attributes; the right-click menu then offers only the path. */
const MAX_MENU_VALUE = 200_000;

const ROW_BASE =
  'group flex h-6 items-center gap-1.5 rounded pr-1.5 font-mono text-xs hover:bg-sunken/50 focus-within:bg-sunken/50';

const COPY_BUTTON =
  'hidden shrink-0 items-center rounded px-1 text-[10px] text-subtle hover:bg-sunken hover:text-ink focus-visible:inline-flex focus-visible:outline focus-visible:outline-1 focus-visible:outline-accent group-focus-within:inline-flex group-hover:inline-flex';

function rowStyle(top: number, depth: number) {
  return {
    position: 'absolute',
    top: 0,
    left: 0,
    width: '100%',
    transform: `translateY(${String(top)}px)`,
    paddingLeft: `${String(depth * 14 + 4)}px`,
  } as const;
}

interface RowProps {
  node: FlatTreeNode;
  top: number;
  position: { index: number; size: number };
  onCopy: (text: string, kind: string) => void;
}

function ScalarRow({ node, top, position, onCopy }: RowProps) {
  const val = node.scalarValue ?? null;
  const copyValue = isRawNumber(val)
    ? val.raw
    : typeof val === 'string'
      ? val
      : String(val);

  return (
    <div
      role="treeitem"
      aria-level={node.depth + 1}
      aria-posinset={position.index}
      aria-setsize={position.size}
      aria-selected={false}
      data-json-path={node.path}
      data-json-label={node.label}
      data-json-value={
        copyValue.length <= MAX_MENU_VALUE ? copyValue : undefined
      }
      style={rowStyle(top, node.depth)}
      className={ROW_BASE}
    >
      {node.label !== undefined && (
        <span className="shrink-0 text-muted">{node.label}:</span>
      )}

      <span className={`${scalarTone(val)} truncate`}>{scalarText(val)}</span>

      <button
        type="button"
        onClick={() => {
          onCopy(copyValue, 'value');
        }}
        className={`${COPY_BUTTON} ml-auto`}
        aria-label={`Copy value of ${node.path}`}
      >
        <Copy className="mr-1 h-3 w-3" />
        val
      </button>

      <button
        type="button"
        onClick={() => {
          onCopy(node.path, 'path');
        }}
        className={COPY_BUTTON}
        aria-label={`Copy path ${node.path}`}
      >
        path
      </button>
    </div>
  );
}

interface ContainerRowProps extends RowProps {
  onToggle: (key: string) => void;
}

function ContainerRow({
  node,
  top,
  position,
  onCopy,
  onToggle,
}: ContainerRowProps) {
  const Chevron = node.isExpanded ? ChevronDown : ChevronRight;
  const summary = node.isArray
    ? `Array(${String(node.childCount)})`
    : `Object(${String(node.childCount)})`;

  return (
    <div
      role="treeitem"
      aria-level={node.depth + 1}
      aria-posinset={position.index}
      aria-setsize={position.size}
      aria-expanded={node.isExpanded}
      aria-selected={false}
      data-json-path={node.path}
      data-json-label={node.label}
      style={rowStyle(top, node.depth)}
      className={ROW_BASE}
    >
      <button
        type="button"
        onClick={() => {
          onToggle(node.key);
        }}
        onKeyDown={(e) => {
          if (e.key === 'ArrowRight' && !node.isExpanded) onToggle(node.key);
          if (e.key === 'ArrowLeft' && node.isExpanded) onToggle(node.key);
        }}
        className="inline-flex min-w-0 items-center gap-1 text-subtle hover:text-ink"
        aria-label={`${node.isExpanded ? 'Collapse' : 'Expand'} ${node.path}`}
      >
        <Chevron className="h-3.5 w-3.5 shrink-0" />

        {node.label !== undefined && (
          <span className="truncate text-muted">{node.label}:</span>
        )}

        <span className="shrink-0 text-subtle">{summary}</span>
      </button>

      <button
        type="button"
        onClick={() => {
          onCopy(node.path, 'path');
        }}
        className={`${COPY_BUTTON} ml-auto`}
        aria-label={`Copy path ${node.path}`}
      >
        path
      </button>
    </div>
  );
}

interface JsonTreeViewProps {
  rawJson: string;
  onCopy?: (msg: string) => void;
}

/**
 * Virtualized collapsible JSON tree inspector powered by @tanstack/react-virtual
 * so large multi-megabyte JSON payloads render smoothly with minimal DOM nodes.
 * Parsing is lossless: integers beyond 2^53 are shown and copied exactly.
 */
export function JsonTreeView({ rawJson, onCopy }: JsonTreeViewProps) {
  // The virtualizer returns functions that React Compiler cannot memoize safely.
  'use no memo';

  const parentRef = useRef<HTMLDivElement>(null);

  const parsed = useMemo<{ value: LosslessJson | null; error: boolean }>(() => {
    try {
      return { value: parseJsonLossless(rawJson), error: false };
    } catch {
      return { value: null, error: true };
    }
  }, [rawJson]);

  const [expandState, setExpandState] = useState<{
    source: string;
    keys: Set<string>;
  } | null>(null);

  const expandedKeys = useMemo(() => {
    if (expandState?.source === rawJson) return expandState.keys;

    return parsed.error
      ? new Set<string>()
      : buildInitialExpanded(parsed.value);
  }, [expandState, parsed, rawJson]);

  const flatNodes = useMemo(() => {
    if (parsed.error) return [];

    const nodes: FlatTreeNode[] = [];

    flattenJsonTree(
      parsed.value,
      expandedKeys,
      { key: '', path: '$', depth: 0 },
      nodes,
    );

    return nodes;
  }, [parsed, expandedKeys]);

  const rowVirtualizer = useVirtualizer({
    count: flatNodes.length,
    getScrollElement: () => parentRef.current,
    estimateSize: () => 24,
    overscan: 12,
  });

  if (parsed.error) {
    return (
      <div className="p-4 text-xs text-subtle">
        Response is not valid JSON. Switch to Pretty or Raw view.
      </div>
    );
  }

  const toggleNode = (key: string) => {
    const next = new Set(expandedKeys);

    if (next.has(key)) {
      next.delete(key);
    } else {
      next.add(key);
    }

    setExpandState({ source: rawJson, keys: next });
  };

  const handleCopy = (text: string, kind: string) => {
    void copyTextToClipboard(text).then((ok) => {
      onCopy?.(ok ? `Copied ${kind} to clipboard` : 'Clipboard copy failed');
    });
  };

  return (
    <div
      ref={parentRef}
      role="tree"
      aria-label="JSON response tree"
      className="h-full min-h-[240px] overflow-auto p-2"
    >
      <div
        style={{
          height: `${String(rowVirtualizer.getTotalSize())}px`,
          width: '100%',
          position: 'relative',
        }}
      >
        {rowVirtualizer.getVirtualItems().map((vRow) => {
          const node = flatNodes[vRow.index];

          if (!node) return null;

          const rowProps: RowProps = {
            node,
            top: vRow.start,
            position: { index: vRow.index + 1, size: flatNodes.length },
            onCopy: handleCopy,
          };

          return node.isContainer ? (
            <ContainerRow key={node.key} {...rowProps} onToggle={toggleNode} />
          ) : (
            <ScalarRow key={node.key} {...rowProps} />
          );
        })}
      </div>
    </div>
  );
}
