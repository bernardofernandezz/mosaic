import { source } from "./source";

export type Item = { name: string; text: string; done: boolean };
export type Topic = { name: string; items: Item[] };
export type Version = {
  number: string;
  name: string;
  /** As in the table of the document, such as "Released 2026-12-29". */
  state: string;
  released: boolean;
  goal: string;
  topics: Topic[];
  proofs: Item[];
  questions: Item[];
  done: number;
  total: number;
};

/**
 * Reads docs/roadmap.md, so the map and the document cannot disagree. What the document has to look like is in
 * docs/operations/development.md. Anything else fails the build, because a part that is left out would not be noticed.
 */
function read(content: string) {
  const [, lead = ""] = content.split(/\n{2,}/);
  const versions: Version[] = [];
  let later: { text: string; names: string[] } | undefined;
  for (const section of content.split(/^## /m).slice(1)) {
    const [head = "", ...parts] = section.split(/^### /m);
    const [title = ""] = head.split("\n", 1);
    const [goal = "", ...rest] = head.slice(title.length).trim().split(/^(?=- )/m);
    if (title.startsWith("Later")) later = { text: goal, names: items(title, rest.join(""), {}).map(({ text }) => text) };
    if (!/^v\d/.test(title)) continue;
    const [, number = "", name = ""] = /^(v[\d.]+): (.+)$/.exec(title) ?? [];
    const state = new RegExp(`^\\| \\[${number}\\]\\S+ \\| (Released [\\d-]+|Next|Planned) \\|`, "m").exec(content)?.[1];

    const topics: Topic[] = [];
    let proofs: Item[] = [];
    let questions: Item[] = [];
    for (const part of parts) {
      const [heading = ""] = part.split("\n", 1);
      const list = part.slice(heading.length);
      const where = `${number}, ${heading}`;
      if (heading === "Exit criteria") proofs = items(where, list, { box: true });
      else if (heading === "Open questions") questions = items(where, list, { name: true });
      else topics.push({ name: heading, items: items(where, list, { box: true, name: true }) });
    }
    if (!name || !state || !goal || rest.length || !topics.length || !proofs.length) {
      throw new Error(`docs/roadmap.md: "${title}" needs a number and a name, a state in the table, a goal in words, topics and exit criteria`);
    }

    const all = topics.flatMap((topic) => topic.items);
    const done = all.filter((item) => item.done).length;
    versions.push({ number, name, state, released: state.startsWith("Released"), goal, topics, proofs, questions, done, total: all.length });
  }
  if (!versions.length || !later) throw new Error("docs/roadmap.md needs versions, and a list of what comes later");
  return { lead, versions, later };
}

/** Reads a list such as "- [x] **Name.** Text". "has" says which of the first two parts every entry needs. */
function items(where: string, list: string, has: { box?: boolean; name?: boolean }): Item[] {
  const [before, ...entries] = list.split(/^- /m);
  if (before?.trim() || !entries.length) throw new Error(`docs/roadmap.md: "${where}" has to be one list`);
  return entries.map((entry) => {
    const [, box, name, text] = /^(?:\[([ x])\] )?(?:\*\*(.+?)\*\* )?(.+)$/.exec(entry.trim().replace(/\s+/g, " ")) ?? [];
    if (!text || !box !== !has.box || !name !== !has.name || /\n\n\S/.test(entry)) {
      throw new Error(`docs/roadmap.md: "${where}" has an entry of another form: ${entry.slice(0, 60)}`);
    }
    return { name: name?.replace(/\.$/, "") ?? "", text, done: box === "x" };
  });
}

export const roadmap = read(source.getPage(["roadmap"])?.data.content ?? "");
