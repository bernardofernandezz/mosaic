"use client";

import { downloads, repository } from "@/lib/links";

import { useWindows } from "./system";

const button =
  "grid min-h-12 place-items-center rounded-[10px] border px-2 text-[15px] font-medium whitespace-nowrap transition duration-[120ms] active:scale-[.98] tablet:px-3.5 tablet:text-[16px]";
const plain = `${button} border-[#2c2f38] bg-ground text-bright hover:border-[#444852] hover:bg-line`;
const primary = `${button} col-span-full border-violet bg-violet text-white hover:border-[#564bf5] hover:bg-[#564bf5]`;

/** Offers the file for this system first. */
export function Downloads() {
  const windows = useWindows();
  const files = [
    <a key="linux" className={windows ? plain : primary} href={downloads.linux}>
      Download for Linux
    </a>,
    <a key="windows" className={windows ? primary : plain} href={downloads.windows}>
      Download for Windows
    </a>,
  ];
  return (
    <div className="mt-8 grid max-w-[440px] gap-2.5 min-[371px]:grid-cols-[auto_auto] tablet:grid-cols-2">
      {windows ? files.reverse() : files}
      <a className={plain} href={repository}>
        Read the source
      </a>
    </div>
  );
}
