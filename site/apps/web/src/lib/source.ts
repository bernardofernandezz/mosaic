import path from "node:path";

import { localMd } from "@fumadocs/local-md";
import { loader } from "fumadocs-core/source";

import { onGitHub } from "./links";

/** Files outside of docs/ that answer a question of a user, and their place on this site. */
const guests: Record<string, string> = {
  "SECURITY.md": "user/security.md",
  "benchmarks/README.md": "user/benchmarks.md",
};

// The pages are the Markdown files of the repository, so every fact keeps its one home.
// ponytail: read once. Restart "bun run dev" to see a change in a document.
const documents = localMd({
  dir: path.resolve(process.cwd(), "../../.."),
  include: ["docs/**/*.md", ...Object.keys(guests)],
  mdOptions: { remarkPlugins: [() => dropTitle] },
});

/** The page shows the title itself. */
function dropTitle(tree: { children: { type: string; depth?: number }[] }) {
  const title = tree.children.findIndex((node) => node.type === "heading" && node.depth === 1);
  if (title >= 0) tree.children.splice(title, 1);
}

const read = await documents.staticSource();

const pages: typeof read = {
  files: [
    ...read.files.map((file) => {
      if (file.type !== "page") return file;
      const title = /^# (.+)$/m.exec(file.data.content)?.[1];
      if (!title) throw new Error(`${file.path} has no title`);
      return { ...file, path: placeOf(file.path), data: { ...file.data, title } };
    }),
    {
      type: "meta",
      path: "meta.json",
      data: {
        pages: ["index", "...user", "---Working on MOSAIC---", "roadmap", "operations", "internals", "adr"],
      },
    },
    { type: "meta", path: "user/meta.json", data: { pages: ["index", ...menuOf("docs/user/README.md")] } },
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

/** The menu of the user guide is its index, so there is only one list. A heading there starts a group. */
function menuOf(guide: string) {
  const file = read.files.find((candidate) => candidate.path === guide);
  const index = file?.type === "page" && file.data.content.split("\n## Documentation index\n")[1];
  if (!index) throw new Error(`${guide} needs the heading "Documentation index"`);
  return Array.from(index.matchAll(/^### (.+)$|^- \[[^\]]+\]\((.+?)\)/gm), ([, group, page = ""]) =>
    group ? `---${group}---` : path.posix.basename(placeOf(path.posix.join(path.posix.dirname(guide), page)), ".md"),
  );
}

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
