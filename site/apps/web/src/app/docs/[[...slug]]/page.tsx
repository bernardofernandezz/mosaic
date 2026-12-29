import { DocsBody, DocsPage, DocsTitle } from "fumadocs-ui/layouts/docs/page";
import defaultComponents from "fumadocs-ui/mdx";
import type { Metadata } from "next";
import { notFound } from "next/navigation";
import type { ComponentProps } from "react";

import { onGitHub } from "@/lib/links";
import { fileOf, resolveLink, source } from "@/lib/source";

type Props = { params: Promise<{ slug?: string[] }> };

async function pageOf({ params }: Props) {
  return source.getPage((await params).slug) ?? notFound();
}

export default async function Page(props: Props) {
  const page = await pageOf(props);
  const { render } = await page.data.load();
  const { body, toc } = await render({
    ...defaultComponents,
    a: ({ href = "", ...rest }: ComponentProps<"a">) => (
      <defaultComponents.a {...rest} href={resolveLink(page.path, href)} />
    ),
  });
  return (
    <DocsPage toc={toc}>
      <DocsTitle>{page.data.title}</DocsTitle>
      <DocsBody>{body}</DocsBody>
      <a className="text-sm text-muted underline underline-offset-4 hover:text-bright" href={onGitHub(fileOf(page.path))}>
        View this page on GitHub
      </a>
    </DocsPage>
  );
}

export function generateStaticParams() {
  return source.generateParams();
}

export async function generateMetadata(props: Props): Promise<Metadata> {
  return { title: (await pageOf(props)).data.title };
}
