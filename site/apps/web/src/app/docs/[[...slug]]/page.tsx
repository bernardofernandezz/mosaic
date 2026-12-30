import { Heading } from "fumadocs-ui/components/heading";
import { DocsBody, DocsPage, DocsTitle } from "fumadocs-ui/layouts/docs/page";
import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import type { ComponentProps } from "react";

import { DocCodeBlock } from "@/components/doc-code";
import { onGitHub } from "@/lib/links";
import { fileOf, resolveLink, source, summaryOf } from "@/lib/source";

type Props = { params: Promise<{ slug?: string[] }> };

async function pageOf({ params }: Props) {
  return source.getPage((await params).slug) ?? notFound();
}

function DocTable(props: ComponentProps<"table">) {
  return (
    <div className="prose-no-margin relative my-6 overflow-auto" tabIndex={0}>
      <table {...props} />
    </div>
  );
}

const headings = {
  h1: (props: ComponentProps<"h1">) => <Heading as="h1" {...props} />,
  h2: (props: ComponentProps<"h2">) => <Heading as="h2" {...props} />,
  h3: (props: ComponentProps<"h3">) => <Heading as="h3" {...props} />,
  h4: (props: ComponentProps<"h4">) => <Heading as="h4" {...props} />,
  h5: (props: ComponentProps<"h5">) => <Heading as="h5" {...props} />,
  h6: (props: ComponentProps<"h6">) => <Heading as="h6" {...props} />,
};

export default async function Page(props: Props) {
  const page = await pageOf(props);
  const { render } = await page.data.load();
  const { body, toc } = await render({
    ...headings,
    table: DocTable,
    pre: DocCodeBlock,
    a: ({ href = "", ...rest }: ComponentProps<"a">) => {
      const target = resolveLink(page.path, href);
      return target.startsWith("/") ? (
        <Link {...rest} href={target} />
      ) : (
        <a {...rest} href={target} rel={target.startsWith("http") ? "noreferrer noopener" : rest.rel} />
      );
    },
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
  const { data, path } = await pageOf(props);
  const content = fileOf(path) === "README.md" ? data.content.slice(data.content.indexOf("## Install")) : data.content;
  return { title: data.title, description: summaryOf(content) };
}
