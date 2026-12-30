import { DocsLayout } from "fumadocs-ui/layouts/docs";
import type { ReactNode } from "react";

import { Brand } from "@/components/brand";
import { Provider } from "@/components/provider";
import { repository } from "@/lib/links";
import { source } from "@/lib/source";

import "./docs.css";

export default function Layout({ children }: { children: ReactNode }) {
  return (
    <Provider>
      <DocsLayout
        tree={source.getPageTree()}
        nav={{ title: <Brand /> }}
        links={[
          { text: "What MOSAIC does", url: "/", active: "none" },
          { text: "Source on GitHub ↗", url: repository, active: "none" },
        ]}
        themeSwitch={{ enabled: false }}
      >
        {children}
      </DocsLayout>
    </Provider>
  );
}
