"use client";

import { Fragment, useState } from "react";

import { Segments, useWindows } from "./system";
import { B, Dim, Heading, Point, section, small, Step, Terminal, TextLink } from "./ui";

const measures = [
  { name: "proportional", linux: "412 MiB", meaning: "shared pages divided between the processes that use them" },
  { name: "private", linux: "371 MiB", windows: "371 MiB", meaning: "pages that only one process uses" },
  { name: "resident", linux: "688 MiB", windows: "688 MiB", meaning: "shared pages counted once per process, so the sum is too high" },
  { name: "commit", windows: "902 MiB", meaning: "what a Windows job limit counts" },
  { name: "swap", linux: "0 B", meaning: "moved out of memory" },
  { name: "cgroup", meaning: "charged to the agent's own cgroup, file cache included" },
];

const systems = {
  linux: { project: "~/code/api", shown: "proportional", note: "" },
  windows: {
    project: undefined,
    shown: "private",
    note: "\nchildren that ended between two scans are missing, so these numbers can be far too low",
  },
};

export function Measures() {
  const windows = useWindows();
  const [chosen, choose] = useState<keyof typeof systems>();
  const name = chosen ?? (windows ? "windows" : "linux");
  const system = systems[name];
  return (
    <section id="measures" className={`${section} scroll-mt-24 grid gap-10 desktop:grid-cols-[400px_1fr] desktop:items-center desktop:gap-14`}>
      <div className="max-w-[36em] min-w-0">
        <Heading size="column">
          A dash, <Step>never a zero.</Step>
        </Heading>
        <p className="mt-8">
          Linux and Windows do not measure the same things. MOSAIC names every measure, and says so when your system has no answer.
        </p>
        <p className="mt-4">
          On Windows, CPU is a lower bound, because Windows does not tell the time of children that have ended.
        </p>
        <p className="mt-4">
          <TextLink href="/docs/user/platforms">What each system supports</TextLink>
        </p>
      </div>
      <div className="min-w-0">
        <Segments legend="System" options={{ linux: "Linux", windows: "Windows" }} value={name} onChange={choose} />
        {/* 14 lines for both systems, so the page does not move. */}
        <Terminal label="Example output of mosaic agents inspect" className="[&>pre]:min-h-[calc(14*1.75em+44px)]">
          {"project  "}
          {system.project ?? <Point>-</Point>}
          {"\n\n"}
          <Dim>{"MEMORY            SIZE  MEANING"}</Dim>
          {measures.map((measure) => {
            const size = measure[name] ?? "-";
            const cells = measure.name.padEnd(12) + size.padStart(10);
            return (
              <Fragment key={measure.name}>
                {"\n"}
                {measure.name === system.shown ? <B>{cells}</B> : size === "-" ? <>{cells.slice(0, -1)}<Point>-</Point></> : cells}
                {`  ${measure.meaning}`}
              </Fragment>
            );
          })}
          {"\n\n"}
          <Dim>CPU</Dim>
          {`\nnow    38% of one CPU\ntotal  5m10s${system.note}`}
        </Terminal>
        <p className={`mt-3.5 ${small}`}>Example output</p>
      </div>
    </section>
  );
}
