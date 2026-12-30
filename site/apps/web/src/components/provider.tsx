"use client";

import { FrameworkProvider } from "fumadocs-core/framework";
import { RootProvider } from "fumadocs-ui/provider/base";
import Link from "next/link";
import { useParams, usePathname, useRouter } from "next/navigation";
import type { ComponentProps, ReactNode } from "react";

import { DeferredSearch } from "./deferred-search";

function FrameworkLink({ href = "#", ...props }: ComponentProps<"a"> & { prefetch?: boolean }) {
  return <Link href={href} {...props} />;
}

/** Provides Fumadocs navigation without pulling in next/image (unused in static export). */
export function NextFramework({ children }: { children: ReactNode }) {
  return (
    <FrameworkProvider usePathname={usePathname} useRouter={useRouter} useParams={useParams} Link={FrameworkLink}>
      {children}
    </FrameworkProvider>
  );
}

export function Provider({ children }: { children: ReactNode }) {
  return (
    <NextFramework>
      <RootProvider theme={{ enabled: false }} search={{ SearchDialog: DeferredSearch }}>
        {children}
      </RootProvider>
    </NextFramework>
  );
}
