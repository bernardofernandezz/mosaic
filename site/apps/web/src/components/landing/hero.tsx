import Link from "next/link";
import type { ComponentType } from "react";

import { Claude, OpenAI, OpenCode } from "@/components/icons";
import { repository, version } from "@/lib/links";

import { B, Dim, Point, small, Window, wrap } from "./ui";

export function Hero() {
  return (
    <section className="relative overflow-clip pt-16" id="top">
      <Ribbon />
      <div className={`${wrap} relative pt-8 tablet:pt-14 desktop:min-h-[870px] desktop:pb-[72px]`}>
        <div className="relative z-2 max-w-[680px] desktop:max-w-[600px]">
          <h1 className="text-[clamp(46px,6.1vw,88px)] leading-[.98] font-semibold tracking-[-.045em] text-balance text-bright">
            See what your coding agents really use.
          </h1>
          <p className="mt-[22px] max-w-[26em] text-[18px] leading-[1.45] tablet:mt-7 tablet:text-[20px]">
            MOSAIC shows how much <B>memory and CPU</B> each agent takes, with every process it started. One small program for
            Linux and Windows.
          </p>
          <div className="mt-8 grid max-w-[440px] grid-cols-2 gap-2.5">
            <a className={`${button} col-span-full border-tint-edge bg-violet/62 text-white shadow-[inset_1px_1px_0_rgb(255_255_255/.35)] hover:bg-violet/80`} href="#install">
              Install MOSAIC
            </a>
            <Link className={`${button} ${quiet}`} href="/docs" prefetch={false}>
              Read the docs
            </Link>
            <a className={`${button} ${quiet}`} href={repository}>
              Read the source
            </a>
          </div>
          <p className={`mt-4 ${small}`}>{version} for x86-64, not for macOS. No account, no root, no telemetry.</p>
        </div>
        <Stage />
      </div>
    </section>
  );
}

const button =
  "grid min-h-12 place-items-center rounded-[10px] border px-2 text-[15px] font-medium whitespace-nowrap backdrop-blur-md transition duration-[120ms] active:scale-[.98] tablet:text-[16px]";
const quiet = "border-white/13 bg-white/4 text-bright hover:border-white/25 hover:bg-white/9";

function Ribbon() {
  return (
    <svg
      className="absolute inset-x-0 top-[440px] h-[calc(100%-440px)] w-full [mask-image:linear-gradient(transparent_50px,#000_260px_70%,transparent)] tablet:top-0 tablet:h-full tablet:opacity-55 desktop:opacity-100"
      viewBox="0 0 1440 900"
      preserveAspectRatio="xMaxYMin slice"
      aria-hidden="true"
    >
      <linearGradient id="ribbon" x1="0" y1="1" x2="1" y2="0">
        <stop stopColor="#655bff" stopOpacity=".6" />
        <stop offset=".45" stopColor="#655bff" stopOpacity=".4" />
        <stop offset="1" stopColor="#655bff" stopOpacity=".04" />
      </linearGradient>
      <linearGradient id="edge" x1="0" y1="1" x2="1" y2="0">
        <stop stopColor="#8b84ff" stopOpacity="0" />
        <stop offset=".4" stopColor="#8b84ff" />
        <stop offset="1" stopColor="#8b84ff" stopOpacity=".25" />
      </linearGradient>
      <path fill="url(#ribbon)" d="M560 900Q850 520 1440 20V330Q960 390 560 900Z" />
      <path fill="none" stroke="url(#edge)" strokeWidth="1.2" d="M560 900Q850 520 1440 20M560 900Q960 390 1440 330" />
    </svg>
  );
}

function Tile({ icon: Icon, className }: { icon: ComponentType<{ className: string }>; className: string }) {
  return (
    <i className={`absolute hidden place-items-center rounded-[26%] glass backdrop-blur-md desktop:grid ${className}`}>
      <Icon className="size-[52%]" />
    </i>
  );
}

function Stage() {
  return (
    <figure
      className="relative h-[330px] tablet:-mt-5 tablet:-ml-10 tablet:h-[690px] tablet:w-[860px] desktop:absolute desktop:inset-y-0 desktop:left-[535px] desktop:m-0 desktop:h-auto"
      aria-label="Example output of MOSAIC"
    >
      <Tile icon={Claude} className="top-[58px] left-[150px] size-[148px] rotate-[-10deg] text-[#d97757]" />
      <Tile icon={OpenAI} className="top-[132px] left-[334px] size-[116px] rotate-[12deg] text-bright" />
      <Tile icon={OpenCode} className="top-[70px] left-[530px] size-[78px] rotate-[14deg] text-bright" />
      <Window
        title="mosaic monitor"
        note="example output"
        className="top-14 left-0 w-full rotate-[-3deg] tablet:top-[70px] tablet:left-[60px] tablet:w-[760px] desktop:top-[278px]"
      >
        <B>2 agents, measured 1s ago</B>
        {"\ncpu 21%   memory 9.42 GiB of 15.5 GiB"}
        <span className="tablet:hidden">
          {"\n\n"}
          <Dim>{"AGENT        STATE     MEMORY PSS  CPU"}</Dim>
          {"\n"}
          <B>claude-code</B>
          {"  running      "}
          <B>412 MiB</B>
          {"  38%\n└ "}
          <B>codex</B>
          {"      running      "}
          <B>198 MiB</B>
          {"   3%\n"}
          <B>opencode</B>
          {"     "}
          <Point>leftover</Point>
          {"    "}
          <B>61.0 MiB</B>
          {"   0%"}
        </span>
        <span className="hidden tablet:inline">
          {"   swap 0 B of 4.00 GiB\n\n"}
          <Dim>{"ID            AGENT        STATE       PID  PROCS  MEMORY PSS  CPU     AGE  PROJECT"}</Dim>
          {"\n3f9a1c2e07bd  "}
          <B>claude-code</B>
          {"  running   81234      7     "}
          <B>412 MiB</B>
          {"  38%  2h 14m  ~/code/api\n5d02b7719ae4  └ "}
          <B>codex</B>
          {"      running   81990      2     "}
          <B>198 MiB</B>
          {"   3%     12m  ~/code/api\nb81e44f0a92c  "}
          <B>opencode</B>
          {"     "}
          <Point>leftover</Point>
          {"  70412      1    "}
          <B>61.0 MiB</B>
          {"   0%   3h 5m  ~/code/web"}
        </span>
      </Window>
      <Window
        title="mosaic agents inspect 3f9a"
        className="hidden rotate-[3deg] tablet:top-[340px] tablet:block tablet:left-[300px] tablet:w-[540px] desktop:top-[548px] desktop:left-[330px]"
      >
        <Dim>{"  PID  NAME             MEMORY PSS  CPU TIME     AGE"}</Dim>
        {"\n81234  "}
        <B>claude</B>
        {`              241 MiB   3m41.2s  2h 14m
81301  └ node             58.4 MiB     12.7s  2h 14m
81340  └ gopls            71.2 MiB    1m9.8s  2h 13m
82410  └ zsh              2.10 MiB      0.1s      8s
82411    └ go             14.6 MiB      1.9s      8s
82455      └ compile      12.3 MiB      2.2s      2s
82456      └ compile      12.4 MiB      2.1s      2s`}
      </Window>
    </figure>
  );
}
