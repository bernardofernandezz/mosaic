import { DocsLayout } from "fumadocs-ui/layouts/docs";
import type { ReactNode } from "react";

import { Brand } from "@/components/brand";
import { repository } from "@/lib/links";
import { source } from "@/lib/source";

export default function Layout({ children }: { children: ReactNode }) {
  return (
    <DocsLayout tree={source.getPageTree()} nav={{ title: <Brand /> }} githubUrl={repository} themeSwitch={{ enabled: false }}>
      {children}
    </DocsLayout>
  );
}
