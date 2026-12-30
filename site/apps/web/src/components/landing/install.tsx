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
    file: downloads.linux,
  },
  windows: {
    commands: `curl.exe -fLo mosaic.exe ${downloads.windows}\n.\\mosaic.exe discover`,
    note: "For PowerShell. Works without a daemon and without a configuration file.",
    file: downloads.windows,
  },
  go: {
    commands: "go install github.com/bernardofernandezz/mosaic/cmd/mosaic@latest\nmosaic discover",
    note: "Needs Go 1.26 or newer.",
    file: undefined,
  },
};

export function Install() {
  const windows = useWindows();
  const [chosen, choose] = useState<keyof typeof ways>();
  const name = chosen ?? (windows ? "windows" : "linux");
  const { commands, note, file } = ways[name];
  return (
    <section className="relative mt-[clamp(120px,16vw,220px)] scroll-mt-14 overflow-clip pt-10 pb-[140px]" id="install">
      <Mark className="absolute right-[-14vw] bottom-[-6vw] h-[36vw] w-[74vw] opacity-16" />
      <div className={`${wrap} relative`}>
        <Heading size="huge">
          Start an agent. <Step>Then run mosaic.</Step>
        </Heading>
        <div className="mt-14 max-w-[960px]">
          <div className="flex items-start justify-between gap-3">
            <Segments legend="Install for" options={{ linux: "Linux, WSL2", windows: "Windows", go: "Go" }} value={name} onChange={choose} />
            <Copy key={name} text={commands} />
          </div>
          <Terminal label="Install commands" className="bg-panel/55! backdrop-blur-xl">
            <span className="text-bright">{commands}</span>
          </Terminal>
          <p className={`mt-3.5 ${small}`}>
            {note} <TextLink href="/docs/user#quickstart">What to do next</TextLink>
          </p>
          <p className={`mt-1.5 ${small}`}>
            {file && (
              <>
                <TextLink href={file}>Download the file</TextLink>
                {" or see "}
              </>
            )}
            <TextLink href={release}>{file ? "checksums and all files" : "Checksums and all files"}</TextLink>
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
      className="min-h-[55px] cursor-pointer rounded-[10px] border border-white/15 bg-white/6 px-[13px] text-[15px] font-medium text-bright backdrop-blur-xl hover:bg-white/12 tablet:px-[18px]"
      aria-live="polite"
      onClick={copy}
    >
      {label}
    </button>
  );
}
