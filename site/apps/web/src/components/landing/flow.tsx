import { Markdown } from "fumadocs-core/content/md";
import Link from "next/link";
import type { ReactNode } from "react";

import type { Item, Topic, Version } from "@/lib/roadmap";
import { resolveLink } from "@/lib/source";

import { B, small, TextLink } from "./ui";

/** The lines of a version are bright when it is released. */
export const lineOf = ({ released }: Version) => (released ? "[--line:var(--color-tint-edge)]" : "[--line:#4a4d57]");

/** What everything hangs on. It is solid as far as versions are released. */
export function Spine({ version }: { version: Version }) {
  return (
    <i
      className={`absolute inset-y-0 left-[9px] border-l-2 border-(--line) desktop:left-1/2 desktop:-translate-x-px ${version.released ? "" : "border-dashed"}`}
    />
  );
}

/** A version on the spine. The tile fills up with what is done. */
export function VersionTile({ version, href }: { version: Version; href: string }) {
  const done = `${(version.done / version.total) * 100}%`;
  return (
    <Link className="relative flex h-14 w-[300px] max-w-full items-center gap-3 px-7 text-[17px] font-medium text-bright" href={href} prefetch={false}>
      <i
        className={`absolute inset-0 -skew-x-24 rounded-[12px] border bg-ground transition-colors hover:border-lilac ${version.done ? "border-tint-edge" : "border-[#4a4d57]"}`}
        style={{ backgroundImage: `linear-gradient(90deg, var(--color-tint) ${done}, transparent ${done})` }}
      />
      <span className="pointer-events-none relative font-mono text-[14px]">{version.number}</span>
      <span className="pointer-events-none relative first-letter:uppercase">{version.name}</span>
    </Link>
  );
}

/** A box to tick, as a tile of the brand. */
function Tick({ done }: { done: boolean }) {
  return (
    <>
      <i className={`mt-[.35em] h-[11px] w-4 shrink-0 -skew-x-24 rounded-[3px] border ${done ? "border-lilac bg-violet" : "border-[#6b6f7a]"}`} />
      <span className="sr-only">{done ? "Done: " : "Planned: "}</span>
    </>
  );
}

/** Text of docs/roadmap.md. Its links start from there. */
export function Text({ children }: { children: string }) {
  return (
    <Markdown
      components={{
        p: ({ children }) => <>{children}</>,
        strong: ({ children }) => <B>{children}</B>,
        code: ({ children }) => <code className="font-mono text-[.88em] text-bright">{children}</code>,
        a: ({ href = "", children }) => <TextLink href={resolveLink("roadmap.md", href)}>{children}</TextLink>,
      }}
    >
      {children}
    </Markdown>
  );
}

/** Opens what there is to say about a node. The browser does it, so it needs no script. */
function Node({ id, className = "", label, children }: { id: string; className?: string; label: ReactNode; children: ReactNode }) {
  return (
    <>
      <button type="button" className={`cursor-pointer [direction:ltr] ${className}`} popoverTarget={id}>
        {label}
      </button>
      <div className="drawer text-left [direction:ltr]" id={id} popover="auto">
        <div className="grid gap-5 p-7 pb-10 tablet:p-10">
          <button
            type="button"
            className="absolute top-4 right-4 grid size-11 cursor-pointer place-items-center rounded-[10px] text-[26px] leading-none hover:bg-white/8 hover:text-bright tablet:top-8 tablet:right-7"
            popoverTarget={id}
            popoverTargetAction="hide"
            aria-label="Close"
          >
            ×
          </button>
          {children}
        </div>
      </div>
    </>
  );
}

const title = "pr-10 text-[28px] leading-[1.1] font-semibold tracking-[-.03em] text-balance text-bright";

/** A topic of a version and what belongs to it. On a wide screen the spine is in the middle, and half of the topics are on its left. */
export function Branch({ version, topic, left }: { version: Version; topic: Topic; left: boolean }) {
  const place = `${version.number}-${topic.name.toLowerCase().replace(/\W+/g, "-")}`;
  return (
    <div className={`tablet:grid tablet:grid-cols-[180px_1fr] tablet:items-center ${left ? "desktop:[direction:rtl]" : ""}`}>
      <h3 className="relative w-fit px-5 py-3 text-[15px] leading-[1.25] font-medium text-bright before:absolute before:end-full before:top-1/2 before:w-[30px] before:border-t-2 before:border-dotted before:border-(--line) tablet:w-full tablet:text-center desktop:before:w-[130px]">
        <i className="absolute inset-0 -skew-x-24 rounded-[9px] border border-(--line) bg-panel" />
        <span className="relative [direction:ltr]">{topic.name}</span>
      </h3>
      <ul className="grid gap-2.5 max-tablet:roots max-tablet:mt-2.5 tablet:twigs">
        {topic.items.map((item, i) => (
          <li key={item.name}>
            <Entry id={`${place}-${i}`} version={version} item={item} />
          </li>
        ))}
      </ul>
    </div>
  );
}

function Entry({ id, version, item }: { id: string; version: Version; item: Item }) {
  const { number, released } = version;
  return (
    <Node
      id={id}
      className={`flex min-h-11 w-full gap-3 rounded-[10px] border border-edge bg-panel px-3.5 py-2.5 text-left text-[15px] leading-[1.4] transition-colors hover:border-[#6b6f7a] hover:bg-raised hover:text-bright ${item.done ? "text-bright" : ""}`}
      label={
        <>
          <Tick done={item.done} />
          <span>
            <Text>{item.name}</Text>
          </span>
        </>
      }
    >
      <h4 className={title}>
        <Text>{item.name}</Text>
      </h4>
      <p>
        <Text>{item.text}</Text>
      </p>
      <p className={`border-t border-edge pt-4 ${small}`}>
        {!item.done ? `Planned for ${number}` : released ? `Part of ${number}` : `Done, and part of ${number}`}
      </p>
    </Node>
  );
}

export const onSpine = "relative w-fit px-5 py-2.5 text-[15px] leading-[1.25] font-medium text-bright";

/** What nobody knows yet. It stands before the topics, because it is answered before them. */
export function Questions({ version: { number, questions } }: { version: Version }) {
  const label = `${questions.length} open ${questions.length === 1 ? "question" : "questions"}`;
  return (
    <Node id={`${number}-questions`} className={onSpine} label={<Slanted dashed>{label}</Slanted>}>
      <h3 className={title}>What nobody knows yet</h3>
      <p>Each question of {number} is answered before the code that depends on it is written.</p>
      <ul className="grid gap-5">
        {questions.map(({ name, text }) => (
          <li key={name} className="border-t border-edge pt-5">
            <h4 className="mb-1.5 text-bright">
              <Text>{name}</Text>
            </h4>
            <Text>{text}</Text>
          </li>
        ))}
      </ul>
    </Node>
  );
}

/** The exit criteria, the last thing between a version and its release. */
export function Gate({ version: { number, proofs } }: { version: Version }) {
  const proven = proofs.filter((proof) => proof.done).length;
  return (
    <Node id={`${number}-gate`} className={onSpine} label={<Slanted>{`${proven} of ${proofs.length} proven`}</Slanted>}>
      <h3 className={title}>What has to be proven</h3>
      <p>{number} is released when all of this is shown and measured, not when the features compile.</p>
      <ul className="grid gap-4 border-t border-edge pt-5">
        {proofs.map(({ text, done }) => (
          <li key={text} className="flex gap-3.5">
            <Tick done={done} />
            <span>
              <Text>{text}</Text>
            </span>
          </li>
        ))}
      </ul>
    </Node>
  );
}

export function Slanted({ dashed, children }: { dashed?: boolean; children: ReactNode }) {
  return (
    <>
      <i className={`absolute inset-0 -skew-x-24 rounded-[9px] border bg-ground transition-colors hover:border-lilac ${dashed ? "border-dashed border-[#6b6f7a]" : "border-[#6b6f7a]"}`} />
      <span className="pointer-events-none relative">{children}</span>
    </>
  );
}
