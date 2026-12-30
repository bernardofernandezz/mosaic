import type { Metadata } from "next";

import { Mark } from "@/components/brand";
import { Branch, Gate, lineOf, onSpine, Questions, Slanted, Spine, Text, VersionTile } from "@/components/landing/flow";
import { Shell } from "@/components/landing/shell";
import { Heading, Step, TextLink, wrap } from "@/components/landing/ui";
import { roadmap, type Version } from "@/lib/roadmap";
import { summaryOf } from "@/lib/source";

import "../global.css";

const { lead, versions, later } = roadmap;

export const metadata: Metadata = { title: "Roadmap", description: summaryOf(lead) };

export default function Page() {
  return (
    <Shell parts={versions.map(({ number }) => ({ id: number, name: number }))}>
      <header className={`${wrap} grid gap-8 pt-32 pb-16 tablet:pt-40 desktop:grid-cols-[1fr_500px] desktop:items-end`}>
        <Heading as="h1">
          Observe first. <Step>Act later.</Step>
        </Heading>
        <div>
          <p>{lead}</p>
          <p className="mt-4">
            A filled tile is done. Select one to read what it brings, or{" "}
            <TextLink href="/docs/roadmap">read it all as one document</TextLink>.
          </p>
        </div>
      </header>
      <div className={`${wrap} flex flex-col desktop:items-center`}>
        <Mark className="h-[30px] w-[62px]" />
      </div>
      {versions.map((version) => (
        <Stage key={version.number} version={version} />
      ))}
      <section className={`${wrap} grid gap-6 pb-24 max-desktop:pl-10 desktop:justify-items-center desktop:text-center`}>
        <h2 className={`${onSpine} max-desktop:-ml-10`}>
          <Slanted dashed>Later, not planned</Slanted>
        </h2>
        <p className="text-[16px]">
          <Text>{later.text}</Text>
        </p>
        <ul className="flex flex-wrap gap-2.5 text-[15px] desktop:justify-center">
          {later.names.map((name) => (
            <li key={name} className="rounded-[10px] border border-dashed border-[#4a4d57] px-3.5 py-2.5">
              {name}
            </li>
          ))}
        </ul>
      </section>
    </Shell>
  );
}

function Stage({ version }: { version: Version }) {
  const { number, state, goal, topics, questions, done, total } = version;
  const half = Math.ceil(topics.length / 2);
  return (
    <section className={`${wrap} relative scroll-mt-24 pt-12 max-desktop:pl-10 ${lineOf(version)}`} id={number}>
      <Spine version={version} />
      <div className="relative grid gap-5 desktop:grid-cols-[1fr_260px_1fr] desktop:items-center">
        <p className="flex flex-wrap items-baseline gap-x-3 desktop:order-1 desktop:block desktop:pr-14 desktop:text-right">
          <b className={`block text-[20px] font-medium ${state === "Next" ? "text-lilac" : "text-bright"}`}>{state}</b>
          {done} of {total} done
        </p>
        <h2 className="max-desktop:order-first max-desktop:-ml-10 desktop:order-2 desktop:justify-self-center">
          <VersionTile version={version} href={`/docs/roadmap#${number.replaceAll(".", "")}-${version.name.replaceAll(" ", "-")}`} />
        </h2>
        <p className="max-w-[34em] text-[16px] desktop:order-3 desktop:pl-14">
          <Text>{goal}</Text>
        </p>
      </div>
      {questions.length > 0 && (
        <div className="relative mt-7 flex desktop:justify-center">
          <Questions version={version} />
        </div>
      )}
      <div className="relative mt-10 grid gap-10 desktop:grid-cols-2 desktop:gap-x-[260px]">
        {[topics.slice(0, half), topics.slice(half)].map((side, i) => (
          <div key={i} className="grid content-start gap-10">
            {side.map((topic) => (
              <Branch key={topic.name} version={version} topic={topic} left={i === 0} />
            ))}
          </div>
        ))}
      </div>
      <div className="relative mt-10 flex pb-12 desktop:justify-center">
        <Gate version={version} />
      </div>
    </section>
  );
}
