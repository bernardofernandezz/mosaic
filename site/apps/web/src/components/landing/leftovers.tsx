import type { ReactNode } from "react";

import { B, Heading, section, slant, Step, TextLink } from "./ui";

export function Leftovers() {
  return (
    <section className={section}>
      <Heading>
        Agents leave. <Step>Their processes stay.</Step>
      </Heading>
      <div
        className="mt-16 font-mono text-[15px] leading-none text-bright"
        role="img"
        aria-label="Timeline of three hours and five minutes. OpenCode exits an hour ago. A node process that it started keeps running until now and holds 61.0 MiB."
      >
        <Lane name="opencode">
          <Bar from={0} to={67.5} />
        </Lane>
        <Lane name="└ node">
          <Bar from={2} to={67.5} />
          <Bar from={67.5} to={100}>
            leftover<span className="hidden tablet:inline">, 61.0 MiB</span>
          </Bar>
        </Lane>
        <div className="grid pb-3.5 text-[13px] text-muted tablet:h-11 tablet:grid-cols-[130px_1fr] tablet:items-center tablet:border-t tablet:border-line tablet:pb-0">
          <div className="relative mr-3.5 h-10 tablet:col-start-2">
            <span className="absolute top-3.5">3h 5m ago</span>
            <span className="absolute top-3.5 left-[67.5%] -translate-x-1/2 tablet:translate-x-0">opencode exits</span>
            <span className="absolute top-3.5 right-0">now</span>
          </div>
        </div>
      </div>
      <p className="mt-10 max-w-[34em] tablet:ml-auto">
        A tool server or a watcher can outlive the agent that started it. MOSAIC remembers who that was, and keeps the process in
        the list <B>until it is gone</B>.
      </p>
      <p className="mt-4 max-w-[34em] tablet:ml-auto">
        Claude Code, Codex and OpenCode are found without configuration. For any other agent,{" "}
        <TextLink href="/docs/user/configuration#your-own-agents">tell MOSAIC the name of its program</TextLink>.
      </p>
    </section>
  );
}

function Lane({ name, children }: { name: string; children: ReactNode }) {
  return (
    <div className="grid gap-2.5 border-t border-line py-3.5 tablet:h-[76px] tablet:grid-cols-[130px_1fr] tablet:items-center tablet:gap-0 tablet:py-0">
      <span>{name}</span>
      <div className="relative mr-3.5 h-10">{children}</div>
    </div>
  );
}

/** Solid while the agent runs. With a label, it is what the agent left behind. */
function Bar({ from, to, children }: { from: number; to: number; children?: ReactNode }) {
  return (
    <div
      className="absolute inset-y-0 flex items-center justify-center text-[12px] whitespace-nowrap tablet:text-[15px]"
      style={{ left: `${from}%`, width: `${to - from}%` }}
    >
      <i className={`absolute inset-x-0.5 inset-y-0 ${slant} ${children ? "border-bright bg-ground" : "border-tint-edge bg-tint"}`} />
      <span className="relative">{children}</span>
    </div>
  );
}
