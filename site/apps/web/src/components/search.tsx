"use client";

import { useStaticSearch } from "fumadocs-core/search/client";
import {
  SearchDialog,
  SearchDialogClose,
  SearchDialogContent,
  SearchDialogHeader,
  SearchDialogIcon,
  SearchDialogInput,
  SearchDialogList,
  SearchDialogOverlay,
} from "fumadocs-ui/components/dialog/search";
import type { SharedProps } from "fumadocs-ui/contexts/search";
import { useEffect, useRef } from "react";

import { NextFramework } from "./provider";

// What the dialog offers before the first letter.
const first = Object.entries({
  "How MOSAIC works, and a quickstart": "/docs/user",
  "Install, update and remove": "/docs/user/install",
  "What each command does": "/docs/user/cli",
  "Settings and your own agents": "/docs/user/configuration",
  "What works on Linux, WSL2 and Windows": "/docs/user/platforms",
  "What it can and cannot do to your agents": "/docs/user/security",
}).map(([content, url]) => ({ type: "page" as const, id: url, content, url }));

export type SearchProps = SharedProps & {
  /** Keystrokes typed while the search chunk was loading for the first time. */
  takeInitialQuery?: () => string;
  onReady?: () => void;
};

function SearchInner({ takeInitialQuery, onReady, ...props }: SearchProps) {
  const search = useStaticSearch({ from: `${process.env.NEXT_PUBLIC_BASE_PATH ?? ""}/api/search` });
  const applied = useRef(false);

  useEffect(() => {
    onReady?.();
    if (!applied.current && takeInitialQuery) {
      applied.current = true;
      const queued = takeInitialQuery();
      if (queued) search.onSearchChange(queued);
    }
  }, [onReady, search, takeInitialQuery]);

  return (
    <SearchDialog {...search} {...props}>
      <SearchDialogOverlay className="bg-ground/40" />
      <SearchDialogContent className="glass bg-panel/60 backdrop-blur-2xl backdrop-saturate-150">
        <SearchDialogHeader>
          <SearchDialogIcon />
          <SearchDialogInput />
          <SearchDialogClose />
        </SearchDialogHeader>
        <SearchDialogList defaultItems={first} />
      </SearchDialogContent>
    </SearchDialog>
  );
}

/** Searches in the browser, because the site has no server. */
export function Search(props: SearchProps) {
  return (
    <NextFramework>
      <SearchInner {...props} />
    </NextFramework>
  );
}
