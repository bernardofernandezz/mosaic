import { onGitHub } from "@/lib/links";

import { B, Heading, section, Terminal, TextLink } from "./ui";

const text = "mt-[18px] max-w-[30em]";

export function PrivateAndScripts() {
  return (
    <section className={`${section} grid gap-[88px] tablet:grid-cols-2 tablet:gap-24`}>
      <div className="min-w-0">
        <Heading size="half">Nothing leaves your machine.</Heading>
        <p className="mt-7 max-w-[30em]">
          There is no account, no telemetry and no network client. MOSAIC runs as your user and answers only to you.
        </p>
        <p className={text}>
          <B>Command lines, environment variables and prompts are never stored.</B> They can hold keys, so MOSAIC drops them once it
          has recognised an agent.
        </p>
        <p className={text}>
          <TextLink href={onGitHub("SECURITY.md")}>What it reads and what it keeps</TextLink>
        </p>
      </div>
      <div className="min-w-0 tablet:pt-40">
        <Heading size="half">Every result is also JSON.</Heading>
        <p className="mt-7 max-w-[30em]">
          <TextLink href="/docs/user/cli#scripts">Keys and exit codes are documented</TextLink>, so a script can rely on them. This
          one lists what agents left behind:
        </p>
        <Terminal label="Example script" className="mt-7">
          {`$ mosaic agents list --json |
    jq -c '.[] | select(.phase == "exited")
      | {integration, project}'

`}
          <B>{'{"integration":"opencode","project":"/home/you/code/web"}'}</B>
        </Terminal>
      </div>
    </section>
  );
}
