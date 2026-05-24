"use client";

import { useState } from "react";

type FaqItem = {
  q: string;
  a: string;
};

type FaqTabsProps = {
  items: FaqItem[];
};

export function FaqTabs({ items }: FaqTabsProps) {
  const [active, setActive] = useState(0);
  const current = items[active];

  return (
    <div className="relative rounded-[8px] border border-line bg-beige-soft/45 p-2">
      <span className="absolute -top-[0.75em] left-3 bg-beige-soft px-2 font-mono text-xs leading-none tracking-[0.18em] text-muted">
        FAQ
      </span>
      <div className="grid grid-cols-3 gap-1">
        {items.map((item, index) => (
          <button
            key={item.q}
            className={`rounded-[6px] px-2 py-2 text-left font-mono text-xs transition sm:px-3 ${
              active === index
                ? "bg-ink text-beige-light"
                : "text-muted hover:bg-line hover:text-ink"
            }`}
            type="button"
            onClick={() => setActive(index)}
          >
            {index === 0 ? "storage" : index === 1 ? "sync" : "install"}
          </button>
        ))}
      </div>
      <div className="px-2 pb-2 pt-4">
        <h3 className="text-lg font-bold leading-6 text-ink">{current.q}</h3>
        <p className="mt-2 text-sm leading-6 text-muted">{current.a}</p>
      </div>
    </div>
  );
}
