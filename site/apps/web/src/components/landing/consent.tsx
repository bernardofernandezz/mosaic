import type { ReactNode } from "react";

import { onGitHub } from "@/lib/links";

import { section, small, TextLink } from "./ui";

const say = "max-w-[1080px] text-[clamp(30px,4.4vw,60px)] leading-[1.12] font-semibold tracking-[-.04em]";
const Loud = ({ children }: { children: ReactNode }) => <b className="font-semibold text-bright">{children}</b>;

const costs = [
  ["Memory", "17.9 MiB PSS", "6.9 MiB private"],
  ["CPU", "0.62% of one CPU", "1.4% of one CPU"],
  ["One scan", "29 ms", "51 ms"],
];

export function Consent() {
  return (
    <section className={section}>
      <h2 className={`mb-[.55em] text-balance text-bright ${say}`}>“Wait, will it kill my agents?”</h2>
      <p className={`text-[#7b7f87] ${say}`}>
        <Loud>No.</Loud> This version <Loud>only observes.</Loud> It never limits, suspends or ends a process of an agent. An agent
        is your work, so <Loud>nothing will ever touch it without your consent.</Loud>
      </p>
      <div className="mt-14 ml-auto w-full max-w-[620px] tablet:mt-20">
        <table className="w-full text-right text-[15px] tabular-nums tablet:text-[17px]">
          <caption className="pb-3 text-left text-[20px] font-medium text-bright">What the daemon itself costs</caption>
          <thead>
            <tr>
              <td />
              <th className="py-[13px] font-normal" scope="col">
                WSL2
              </th>
              <th className="py-[13px] font-normal" scope="col">
                Windows
              </th>
            </tr>
          </thead>
          <tbody>
            {costs.map(([name, wsl, windows]) => (
              <tr key={name} className="border-t border-edge">
                <th className="py-[13px] text-left font-normal" scope="row">
                  {name}
                </th>
                <td className="py-[13px] text-bright">{wsl}</td>
                <td className="py-[13px] text-bright">{windows}</td>
              </tr>
            ))}
          </tbody>
        </table>
        <p className={`mt-4 ${small}`}>
          Medians of three 30-second runs with eight synthetic agents on one Core i7-12700T.{" "}
          <TextLink href={onGitHub("benchmarks/README.md#results")}>Method and full results</TextLink>
        </p>
      </div>
    </section>
  );
}
