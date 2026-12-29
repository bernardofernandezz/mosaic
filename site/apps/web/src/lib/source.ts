import path from "node:path";

import { localMd } from "@fumadocs/local-md";
import { loader } from "fumadocs-core/source";

import { onGitHub } from "./links";

// The pages are the Markdown files of the repository, so every fact keeps its one home.
// ponytail: read once. Restart "bun run dev" to see a change in docs/.
const docs = localMd({
  dir: path.resolve(process.cwd(), "../../../docs"),
  include: ["**/*.md"],
  mdOptions: { remarkPlugins: [() => removeTitle] },
});

// The page shows the title itself.
function removeTitle(tree: { children: { type: string; depth?: number }[] }) {
  const title = tree.children.findIndex((node) => node.type === "heading" && node.depth === 1);
  if (title >= 0) tree.children.splice(title, 1);
}

const read = await docs.staticSource();

const pages: typeof read = {
  files: [
    ...read.files.map((file) => {
      if (file.type !== "page") return file;
      const title = /^# (.+)$/m.exec(file.data.content)?.[1];
      if (!title) throw new Error(`docs/${file.path} has no title`);
      return { ...file, path: asIndex(file.path), data: { ...file.data, title } };
    }),
    {
      type: "meta",
      path: "meta.json",
      data: {
        pages: ["index", "---Using MOSAIC---", "...user", "roadmap", "---Working on MOSAIC---", "operations", "internals", "adr"],
      },
    },
    { type: "meta", path: "adr/meta.json", data: { title: "Decision records" } },
  ],
};

export const source = loader(pages, {
  baseUrl: "/docs",
  // "internals/00_glossary.md" is /docs/internals/glossary.
  slugs: (file) =>
    file.path
      .replace(/\.md$/, "")
      .split("/")
      .map((part) => part.replace(/^\d+_/, ""))
      .filter((part) => part !== "index"),
});

function asIndex(file: string) {
  return file.replace(/(^|\/)README\.md$/, "$1index.md");
}

/** Where a link of a page leads on this site. Files that are not a page are on GitHub. */
export function resolveLink(page: string, href: string) {
  if (/^([a-z]+:|#)/.test(href)) return href;
  const [target = "", hash] = href.split("#");
  const file = path.posix.join("docs", path.posix.dirname(page), target);
  const anchor = hash ? `#${hash}` : "";
  if (!/^docs\/.+\.md$/.test(file)) return onGitHub(file) + anchor;
  const linked = source.getPages().find((candidate) => candidate.path === asIndex(file.slice("docs/".length)));
  if (!linked) throw new Error(`docs/${page} links to ${href}, which does not exist`);
  return linked.url + anchor;
}

/** The file of a page in the repository. */
export function fileOf(page: string) {
  return `docs/${page.replace(/(^|\/)index\.md$/, "$1README.md")}`;
}
