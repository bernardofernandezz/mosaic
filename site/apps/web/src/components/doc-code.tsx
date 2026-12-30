"use client";

import { type ComponentProps, useRef, useState } from "react";

function CopyCode({ area }: { area: React.RefObject<HTMLDivElement | null> }) {
  const [copied, setCopied] = useState(false);
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);

  async function onCopy() {
    const pre = area.current?.getElementsByTagName("pre").item(0);
    if (!pre) return;
    const clone = pre.cloneNode(true) as HTMLElement;
    for (const node of clone.querySelectorAll(".nd-copy-ignore")) node.replaceWith("\n");
    try {
      await navigator.clipboard.writeText(clone.textContent ?? "");
      setCopied(true);
      clearTimeout(timer.current);
      timer.current = setTimeout(() => setCopied(false), 1500);
    } catch {
      // Clipboard unavailable.
    }
  }

  return (
    <button
      type="button"
      data-checked={copied || undefined}
      aria-live="polite"
      onClick={onCopy}
      className="inline-flex size-6.5 cursor-pointer items-center justify-center rounded-md p-1 text-fd-muted-foreground transition-colors hover:bg-fd-accent hover:text-fd-accent-foreground data-checked:text-fd-accent-foreground"
    >
      {copied ? (
        <svg viewBox="0 0 24 24" className="size-3.5" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
          <path d="M20 6 9 17l-5-5" />
        </svg>
      ) : (
        <svg viewBox="0 0 24 24" className="size-3.5" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
          <rect width="8" height="4" x="8" y="2" rx="1" ry="1" />
          <path d="M16 4h2a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2h2" />
        </svg>
      )}
      <span className="sr-only">{copied ? "Copied Text" : "Copy Text"}</span>
    </button>
  );
}

/** Matches Fumadocs' CodeBlock styling without importing Base UI Tabs. */
export function DocCodeBlock({ children, className, ...props }: ComponentProps<"pre">) {
  const area = useRef<HTMLDivElement>(null);
  return (
    <figure
      dir="ltr"
      tabIndex={-1}
      className="shiki not-prose relative my-4 overflow-hidden rounded-xl border bg-fd-card text-sm"
    >
      <div className="absolute top-3 right-2 z-2 rounded-lg text-fd-muted-foreground backdrop-blur-lg">
        <CopyCode area={area} />
      </div>
      <div
        ref={area}
        tabIndex={0}
        className="fd-scroll-container max-h-[600px] overflow-auto py-3.5 text-[0.8125rem] focus-visible:ring-2 focus-visible:ring-fd-ring focus-visible:outline-hidden focus-visible:ring-inset"
        style={{ "--padding-right": "calc(var(--spacing) * 8)" } as React.CSSProperties}
      >
        <pre {...props} className={`w-max min-w-full *:flex *:flex-col ${className ?? ""}`}>
          {children}
        </pre>
      </div>
    </figure>
  );
}
