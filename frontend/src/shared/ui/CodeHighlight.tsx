import { useState, useEffect } from 'react';

import {
  type TapaCodeLang,
  type TapaCodeTheme,
  getShikiHighlighter,
} from '@/shared/lib/shiki';

const MAX_HIGHLIGHT_CHARS = 256 * 1024;

interface CodeHighlightProps {
  code: string;
  lang: TapaCodeLang;
  theme: TapaCodeTheme;
  fontSize?: number;
}

/**
 * Renders read-only syntax-highlighted code with Shiki using the Lantern themes.
 * Guards against multi-hundred-kilobyte payloads by falling back to fast plain monospace
 * above 256 KB so the WebView thread remains responsive.
 */
export function CodeHighlight({
  code,
  lang,
  theme,
  fontSize = 13,
}: CodeHighlightProps) {
  const cacheKey = `${lang}:${theme}:${code}`;
  const [rendered, setRendered] = useState<{
    key: string;
    html: string;
  } | null>(null);
  const tooLarge = code.length > MAX_HIGHLIGHT_CHARS;

  useEffect(() => {
    if (tooLarge) return;
    let active = true;
    void getShikiHighlighter()
      .then((highlighter) => {
        if (!active) return;
        const html = highlighter.codeToHtml(code, { lang, theme });
        setRendered({ key: cacheKey, html });
      })
      .catch(() => {
        // Fallback plain <pre> stays visible if Shiki fails to load
      });

    return () => {
      active = false;
    };
  }, [cacheKey, code, lang, theme, tooLarge]);

  const activeHtml = rendered?.key === cacheKey ? rendered.html : null;

  if (tooLarge || !activeHtml) {
    return (
      <pre
        className="m-0 overflow-auto p-3 font-mono leading-relaxed text-ink"
        style={{ fontSize }}
      >
        {code}
      </pre>
    );
  }

  return (
    <div
      className="overflow-auto [&>pre]:m-0 [&>pre]:p-3 [&>pre]:leading-relaxed"
      style={{ fontSize }}
      dangerouslySetInnerHTML={{ __html: activeHtml }}
    />
  );
}
