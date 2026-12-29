"use client";

import { useState } from "react";

import { Mark } from "@/components/brand";
import { downloads, release } from "@/lib/links";

import { Segments, useWindows } from "./system";
import { Heading, small, Step, Terminal, TextLink, wrap } from "./ui";

const ways = {
  linux: {
    commands: `curl -fLo mosaic ${downloads.linux}\nchmod +x mosaic\n./mosaic discover`,
    note: "Works without a daemon and without a configuration file.",
  },
  windows: {
    commands: `curl.exe -fLo mosaic.exe ${downloads.windows}\n.\\mosaic.exe discover`,
    note: "For PowerShell. Works without a daemon and without a configuration file.",
  },
  go: {
    commands: "go install github.com/bernardofernandezz/mosaic/cmd/mosaic@latest\nmosaic discover",
    note: "Needs Go 1.26 or newer.",
  },
};

export function Install() {
  const windows = useWindows();
  const [chosen, choose] = useState<keyof typeof ways>();
  const name = chosen ?? (windows ? "windows" : "linux");
  const { commands, note } = ways[name];
  return (
    <section className="relative mt-[clamp(120px,16vw,220px)] scroll-mt-16 overflow-clip pt-10 pb-[140px]" id="install">
      <Mark className="absolute right-[-14vw] bottom-[-6vw] h-[36vw] w-[74vw] opacity-13" />
      <div className={`${wrap} relative`}>
        <Heading size="huge">
          Start an agent. <Step>Then run mosaic.</Step>
        </Heading>
        <div className="mt-14 max-w-[960px]">
          <div className="flex items-start justify-between gap-3">
            <Segments legend="Install for" options={{ linux: "Linux, WSL2", windows: "Windows", go: "Go" }} value={name} onChange={choose} />
            <Copy key={name} text={commands} />
          </div>
          <Terminal label="Install commands">
            <span className="text-bright">{commands}</span>
          </Terminal>
          <p className={`mt-3.5 ${small}`}>
            {note} <TextLink href={release}>Checksums and all files</TextLink>
          </p>
        </div>
      </div>
    </section>
  );
}

function Copy({ text }: { text: string }) {
  const [label, setLabel] = useState("Copy");
  async function copy() {
    try {
      await navigator.clipboard.writeText(text);
      setLabel("Copied");
    } catch {
      setLabel("Copy failed");
    }
    setTimeout(() => setLabel("Copy"), 2000);
  }
  return (
    <button
      type="button"
      className="min-h-[47px] cursor-pointer rounded-[10px] border border-[#2c2f38] bg-ground px-[13px] text-[15px] font-medium text-bright hover:bg-line tablet:px-[18px]"
      aria-live="polite"
      onClick={copy}
    >
      {label}
    </button>
  );
}
