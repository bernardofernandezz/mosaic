import type { Metadata } from "next";

import { Mark } from "@/components/brand";
import { Heading, TextLink, wrap } from "@/components/landing/ui";

import "./global.css";

export const metadata: Metadata = { title: "Page not found" };

export default function NotFound() {
  return (
    <main className={`${wrap} grid min-h-svh content-center gap-7 text-[18px] text-muted`}>
      <Mark className="h-[34px] w-[70px]" />
      <Heading>This page is gone.</Heading>
      <p>It moved, or it never existed.</p>
      <p className="flex gap-6">
        <TextLink href="/">What MOSAIC does</TextLink>
        <TextLink href="/docs">Documentation</TextLink>
      </p>
    </main>
  );
}
