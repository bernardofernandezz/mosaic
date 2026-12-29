"use client";

import { type ReactNode, useSyncExternalStore } from "react";

const never = () => () => {};

/** Whether this browser runs on Windows. The exported page does not know yet, so it says no. */
export function useWindows() {
  return useSyncExternalStore(
    never,
    () => navigator.userAgent.includes("Windows"),
    () => false,
  );
}

export function Segments<Value extends string>(props: {
  legend: string;
  options: Record<Value, ReactNode>;
  value: Value;
  onChange: (value: Value) => void;
}) {
  return (
    <fieldset className="mb-3.5 inline-flex rounded-[10px] border border-edge p-1">
      <legend className="sr-only">{props.legend}</legend>
      {(Object.keys(props.options) as Value[]).map((option) => (
        <label
          key={option}
          className="relative cursor-pointer rounded-[7px] px-[11px] py-[9px] text-[15px] leading-[1.4] hover:text-bright has-checked:bg-raised has-checked:text-bright has-focus-visible:outline-2 has-focus-visible:outline-offset-2 has-focus-visible:outline-lilac tablet:px-4"
        >
          <input
            type="radio"
            className="pointer-events-none absolute opacity-0"
            name={props.legend}
            checked={props.value === option}
            onChange={() => props.onChange(option)}
          />
          {props.options[option]}
        </label>
      ))}
    </fieldset>
  );
}
