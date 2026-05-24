"use client";

import { useEffect, useState } from "react";

export function CustomCursor() {
  const [position, setPosition] = useState({ x: -100, y: -100 });
  const [mode, setMode] = useState<"default" | "copy" | "external">("default");
  const [pressed, setPressed] = useState(false);

  useEffect(() => {
    const move = (event: PointerEvent) => {
      const target = event.target as Element;
      setPosition({ x: event.clientX, y: event.clientY });
      if (target.closest("[data-external-zone]")) {
        setMode("external");
      } else if (target.closest("[data-copy-zone]")) {
        setMode("copy");
      } else {
        setMode("default");
      }
    };
    const down = () => setPressed(true);
    const up = () => setPressed(false);

    window.addEventListener("pointermove", move);
    window.addEventListener("pointerdown", down);
    window.addEventListener("pointerup", up);
    return () => {
      window.removeEventListener("pointermove", move);
      window.removeEventListener("pointerdown", down);
      window.removeEventListener("pointerup", up);
    };
  }, []);

  return (
    <div
      className={`pointer-events-none fixed left-0 top-0 z-[100] hidden -translate-x-1/2 -translate-y-1/2 place-items-center rounded-full border transition-[width,height,background-color,border-color,color] duration-150 ease-out lg:grid ${
        mode !== "default"
          ? "size-11 border-beige bg-ink text-beige"
          : "size-5 border-muted/40 bg-muted/25 text-muted"
      }`}
      style={{
        transform: `translate(${position.x}px, ${position.y}px) translate(-50%, -50%) scale(${
          pressed ? 1.28 : 1
        })`,
      }}
    >
      <span
        className={`relative h-[22px] w-[22px] transition-opacity ${
          mode === "copy" ? "opacity-100" : "opacity-0"
        }`}
      >
        <span className="absolute right-0 top-0 h-[17px] w-[17px] rounded-[4px] border-2 border-current" />
        <span className="absolute bottom-0 left-0 h-[17px] w-[17px] rounded-[4px] border-2 border-current bg-ink" />
      </span>
      <svg
        className={`absolute size-6 transition-opacity ${
          mode === "external" ? "opacity-100" : "opacity-0"
        }`}
        viewBox="0 0 24 24"
        fill="none"
        aria-hidden="true"
      >
        <path
          d="M7 17 17 7M9 7h8v8"
          stroke="currentColor"
          strokeLinecap="round"
          strokeLinejoin="round"
          strokeWidth="2.5"
        />
      </svg>
    </div>
  );
}
