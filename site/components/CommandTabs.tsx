"use client";

import { useState } from "react";

type CommandTab = {
  keyName: string;
  label: string;
  body: string;
};

type CommandTabsProps = {
  items: CommandTab[];
};

export function CommandTabs({ items }: CommandTabsProps) {
  const [active, setActive] = useState(0);
  const current = items[active];

  return (
    <div className="relative rounded-[8px] border border-line bg-beige-soft/45 p-2">
      <span className="absolute -top-[0.75em] left-3 bg-beige-soft px-2 font-mono text-xs leading-none tracking-[0.18em] text-muted">
        Commands
      </span>
      <div className="grid grid-cols-3 gap-1 sm:grid-cols-5">
        {items.map((item, index) => (
          <button
            key={item.keyName}
            className={`rounded-[6px] px-2 py-2 text-left font-mono text-xs transition sm:px-3 ${
              active === index
                ? "bg-ink text-beige-light"
                : "text-muted hover:bg-line hover:text-ink"
            }`}
            type="button"
            onClick={() => setActive(index)}
          >
            {item.keyName}
          </button>
        ))}
      </div>
      <div className="px-2 pb-2 pt-4">
        <h3 className="text-lg font-bold leading-6 text-ink">
          {current.label}
        </h3>
        <p className="mt-2 text-sm leading-6 text-muted">{current.body}</p>
      </div>
    </div>
  );
}
