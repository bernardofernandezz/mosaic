import type { ComponentProps } from "react";

/** The folded M of the brand. It needs MarkGradients on the page. */
export function Mark(props: ComponentProps<"svg">) {
  return (
    <svg viewBox="90 122 1217 586" aria-hidden="true" {...props}>
      <path fill="url(#mark-middle)" d="M690 165 840 370 700 660 566 460Z" />
      <path fill="url(#mark-right)" d="M1307 200V708H1290L1120 438Z" />
      <path
        fill="#f5f5f5"
        d="M90 708 430 158Q452 122 490 122H630Q668 122 690 165L566 460 422 678Q402 708 372 708ZM1040 122H1307V205L920 680Q895 708 865 708H765Q735 705 712 675 692 645 705 620L835 372 990 158Q1012 124 1040 122Z"
      />
      <path fill="url(#mark-shade)" d="M455 128Q470 122 490 122H630Q668 122 690 165L566 460 480 290Z" />
    </svg>
  );
}

/** Once per page. Fumadocs renders the mark twice and hides one, and a gradient in a hidden element paints nothing. */
export function MarkGradients() {
  return (
    <svg className="absolute size-0" aria-hidden="true">
      <linearGradient id="mark-middle" gradientUnits="userSpaceOnUse" x1="690" y1="165" x2="720" y2="640">
        <stop stopColor="#8d8d92" />
        <stop offset=".45" stopColor="#2c2c30" />
        <stop offset="1" stopColor="#4b4b50" />
      </linearGradient>
      <linearGradient id="mark-right" gradientUnits="userSpaceOnUse" x1="1150" y1="450" x2="1307" y2="420">
        <stop stopColor="#242428" />
        <stop offset="1" stopColor="#b4b4ba" />
      </linearGradient>
      <linearGradient id="mark-shade" gradientUnits="userSpaceOnUse" x1="500" y1="300" x2="640" y2="345">
        <stop stopColor="#8d8d92" stopOpacity="0" />
        <stop offset="1" stopColor="#8d8d92" stopOpacity=".75" />
      </linearGradient>
    </svg>
  );
}

export function Brand() {
  return (
    <span className="flex items-center gap-2.5 text-[15px] font-medium tracking-[.2em] text-bright tablet:gap-3 tablet:text-[17px]">
      <Mark className="h-[18px] w-[37px]" />
      MOSAIC
    </span>
  );
}
