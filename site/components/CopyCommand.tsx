"use client";

import { useState } from "react";

type CopyCommandProps = {
  command: string;
};

export function CopyCommand({ command }: CopyCommandProps) {
  const [pressed, setPressed] = useState(false);

  async function copyCommand() {
    await navigator.clipboard.writeText(command);
    setPressed(true);
    window.setTimeout(() => setPressed(false), 160);
  }

  return (
    <div
      data-copy-zone
      className="h-full w-full overflow-hidden rounded-2xl border border-[#5f615c] bg-[#20211f] shadow-[0_18px_44px_rgba(47,45,43,0.12)]"
    >
      <div className="flex h-8 items-center gap-1.5 border-b border-[#343631] bg-[#292b27] px-3 sm:h-10 sm:gap-2 sm:px-4">
        <span className="size-2 rounded-full bg-[#ff5f57] sm:size-2.5" />
        <span className="size-2 rounded-full bg-[#ffbd2e] sm:size-2.5" />
        <span className="size-2 rounded-full bg-[#28c840] sm:size-2.5" />
        <span className="ml-2 truncate text-xs font-bold text-[#b7b8b2]">
          install
        </span>
      </div>

      <div className="flex h-[calc(100%-2rem)] items-center justify-between gap-3 bg-ink px-3 font-mono text-sm font-bold text-beige-light sm:h-[calc(100%-2.5rem)] sm:gap-4 sm:px-5 sm:text-xl">
        <code className="min-w-0 truncate tracking-normal">
          <span className="text-red">$</span> {command}
        </code>
        <button
          className={`relative grid size-9 shrink-0 place-items-center rounded-xl text-beige transition-transform duration-150 ease-out hover:text-beige-light sm:size-12 ${
            pressed ? "scale-110" : "scale-100"
          } md:hidden`}
          type="button"
          aria-label="Copy install command"
          onClick={copyCommand}
        >
          <span className="relative h-5 w-5 shrink-0 sm:h-[26px] sm:w-[26px]">
            <span className="absolute right-0 top-0 h-4 w-4 rounded-[4px] border-2 border-current sm:h-[20px] sm:w-[20px] sm:rounded-[5px]" />
            <span className="absolute bottom-0 left-0 h-4 w-4 rounded-[4px] border-2 border-current bg-ink sm:h-[20px] sm:w-[20px] sm:rounded-[5px]" />
          </span>
        </button>
      </div>
    </div>
  );
}
