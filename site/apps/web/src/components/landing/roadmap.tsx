import { source } from "@/lib/source";

import { Heading, section, Step, TextLink } from "./ui";

const steps = [
  { plan: "observe", title: "See what agents use", text: "Out now." },
  { plan: "know the session", title: "Know the session", text: "Whether an agent is working or waiting." },
  { plan: "start inside limits", title: "Start inside limits", text: "Memory and CPU limits for agents you start through MOSAIC." },
  { plan: "decide", title: "Decide", text: "New agents wait while memory is short, by rules you can read." },
  { plan: "hibernate and restore", title: "Hibernate and restore", text: "End an idle agent and bring its session back." },
];

/** The number is in the heading of the plan, such as "## v0.0.1: observe". */
function versionOf(plan: string) {
  const version = source.getPage(["roadmap"])?.data.content.match(new RegExp(`^## (v\\S+): ${plan}$`, "m"))?.[1];
  if (!version) throw new Error(`docs/roadmap.md has no version with the plan "${plan}"`);
  return version;
}

export function Roadmap() {
  return (
    <section className={`${section} scroll-mt-24`} id="roadmap">
      <Heading>
        Observe first. <Step>Act later.</Step>
      </Heading>
      <ol className="mt-12 grid gap-7 tablet:mt-[72px] tablet:grid-cols-5 tablet:gap-6">
        {steps.map(({ plan, title, text }, i) => (
          <li key={plan} className="grid grid-cols-[72px_1fr] text-[16px] leading-[1.45] tablet:block">
            <i
              className={`row-span-3 mt-0.5 ml-1.5 block h-[26px] w-10 -skew-x-24 rounded-[7px] border tablet:mt-0 tablet:mb-6 tablet:ml-3 tablet:h-[52px] tablet:w-[84px] tablet:rounded-[10px] ${i === 0 ? "border-tint-edge bg-tint" : "border-[#4a4d57]"}`}
            />
            <span className="font-mono text-[14px] leading-none">{versionOf(plan)}</span>
            <h3 className="mt-2.5 mb-1.5 text-[20px] leading-[1.2] font-medium tracking-[-.02em] text-bright">{title}</h3>
            <p>{text}</p>
          </li>
        ))}
      </ol>
      <p className="mt-10 max-w-[34em] tablet:ml-auto">
        A version ships when its exit criteria are met and measured, so there are no dates.{" "}
        <TextLink href="/docs/roadmap">Read the roadmap</TextLink>
      </p>
    </section>
  );
}
