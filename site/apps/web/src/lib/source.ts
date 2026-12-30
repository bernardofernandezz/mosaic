import path from "node:path";

import { localMd } from "@fumadocs/local-md";
import { loader } from "fumadocs-core/source";

import { onGitHub } from "./links";

/** Files outside of docs/ that answer a question of a user, and their place in the menu. */
const guests: Record<string, string> = {
  "README.md": "user/install.md",
  "SECURITY.md": "user/security.md",
  "benchmarks/README.md": "user/benchmarks.md",
};

// The pages are the Markdown files of the repository, so every fact keeps its one home.
// ponytail: read once. Restart "bun run dev" to see a change in a document.
const documents = localMd({
  dir: path.resolve(process.cwd(), "../../.."),
  include: ["docs/**/*.md", ...Object.keys(guests)],
  mdOptions: { remarkPlugins: [() => trim] },
});

type Tree = { children: { type: string; depth?: number; children?: { value?: string }[] }[] };

/** The page shows the title itself. Of the README it shows only how to start, because the rest is the landing page. */
function trim(tree: Tree, file: { path?: string }) {
  const heading = (depth: number, text?: string) =>
    tree.children.findIndex((node) => node.type === "heading" && node.depth === depth && (!text || node.children?.[0]?.value === text));
  if (file.path && path.resolve(file.path) === path.resolve(process.cwd(), "../../../README.md")) {
    const [from, to] = [heading(2, "Install"), heading(2, "Documentation")];
    if (from < 0 || to < from) throw new Error("README.md needs the headings Install and Documentation, in this order");
    tree.children = tree.children.slice(from, to);
  }
  const title = heading(1);
  if (title >= 0) tree.children.splice(title, 1);
}

const read = await documents.staticSource();

const pages: typeof read = {
  files: [
    ...read.files.map((file) => {
      if (file.type !== "page") return file;
      const title = file.path === "README.md" ? "Install and first run" : /^# (.+)$/m.exec(file.data.content)?.[1];
      if (!title) throw new Error(`${file.path} has no title`);
      return { ...file, path: placeOf(file.path), data: { ...file.data, title } };
    }),
    {
      type: "meta",
      path: "meta.json",
      data: {
        pages: ["index", "---Using MOSAIC---", "...user", "---Working on MOSAIC---", "roadmap", "operations", "internals", "adr"],
      },
    },
    {
      type: "meta",
      path: "user/meta.json",
      data: { pages: ["install", "cli", "configuration", "platforms", "security", "benchmarks", "..."] },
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

/** The place of a file on this site, such as "index.md" for docs/README.md. */
function placeOf(file: string) {
  return guests[file] ?? file.replace(/^docs\//, "").replace(/(^|\/)README\.md$/, "$1index.md");
}

/** The file of a page in the repository. */
export function fileOf(page: string) {
  const guest = Object.keys(guests).find((file) => guests[file] === page);
  return guest ?? `docs/${page.replace(/(^|\/)index\.md$/, "$1README.md")}`;
}

/** Where a link of a page leads on this site. Files that are not a page are on GitHub. */
export function resolveLink(page: string, href: string) {
  if (/^([a-z]+:|#)/.test(href)) return href;
  const [target = "", hash] = href.split("#");
  const file = path.posix.join(path.posix.dirname(fileOf(page)), target);
  const anchor = hash ? `#${hash}` : "";
  if (!guests[file] && !/^docs\/.+\.md$/.test(file)) return onGitHub(file) + anchor;
  const linked = source.getPages().find((candidate) => candidate.path === placeOf(file));
  if (!linked) throw new Error(`${fileOf(page)} links to ${href}, which does not exist`);
  return linked.url + anchor;
}

/** The first paragraph, for search engines and link previews. */
export function summaryOf(content: string) {
  const paragraph = content
    .replace(/^```[^]*?^```$/gm, "")
    .split(/\n{2,}/)
    .find((block) => /^[A-Z`]/.test(block));
  const text = paragraph?.replace(/\[([^\]]*)\]\([^)]*\)/g, "$1").replace(/[`*]/g, "").replace(/\s+/g, " ").trim();
  return text && text.length > 160 ? `${text.slice(0, 157).replace(/\s\S*$/, "")}...` : text;
}
