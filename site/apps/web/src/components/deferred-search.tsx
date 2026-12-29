"use client";

import type { SharedProps } from "fumadocs-ui/contexts/search";
import { lazy, Suspense, useCallback, useEffect, useRef, useState } from "react";

const LazySearch = lazy(() => import("./search").then((m) => ({ default: m.Search })));

/** Loads the search engine and dialog only when first opened, keeping any keystrokes typed meanwhile. */
export function DeferredSearch(props: SharedProps) {
  const [loaded, setLoaded] = useState(false);
  const ready = useRef(false);
  const buffer = useRef("");

  if (props.open && !loaded) setLoaded(true);

  useEffect(() => {
    if (!props.open || ready.current) return;
    const onKeyDown = (event: KeyboardEvent) => {
      if (ready.current) return;
      if (event.key === "Escape") {
        props.onOpenChange(false);
        return;
      }
      if (event.key === "Backspace") {
        buffer.current = buffer.current.slice(0, -1);
        event.preventDefault();
      } else if (event.key.length === 1 && !event.ctrlKey && !event.metaKey && !event.altKey) {
        buffer.current += event.key;
        event.preventDefault();
      }
    };
    addEventListener("keydown", onKeyDown, { capture: true });
    return () => removeEventListener("keydown", onKeyDown, { capture: true });
  }, [props.open, props.onOpenChange]);

  const onReady = useCallback(() => {
    ready.current = true;
  }, []);

  const takeInitialQuery = useCallback(() => {
    const q = buffer.current;
    buffer.current = "";
    return q;
  }, []);

  if (!loaded) return null;
  return (
    <Suspense fallback={null}>
      <LazySearch {...props} onReady={onReady} takeInitialQuery={takeInitialQuery} />
    </Suspense>
  );
}
