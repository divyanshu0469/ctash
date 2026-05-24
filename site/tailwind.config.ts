import type { Config } from "tailwindcss";

const config: Config = {
  content: [
    "./app/**/*.{js,ts,jsx,tsx,mdx}",
    "./components/**/*.{js,ts,jsx,tsx,mdx}",
  ],
  theme: {
    extend: {
      colors: {
        ink: "#2f2d2b",
        muted: "#6f6861",
        line: "#d8cab9",
        beige: "#eadcc6",
        "beige-light": "#f8f1e7",
        "beige-soft": "#f2e6d5",
        red: "#b53a43",
      },
      fontFamily: {
        sans: [
          "var(--font-sans)",
          "Inter",
          "ui-sans-serif",
          "system-ui",
          "sans-serif",
        ],
        mono: [
          "var(--font-mono)",
          "SFMono-Regular",
          "Menlo",
          "monospace",
        ],
      },
      maxWidth: {
        site: "700px",
      },
    },
  },
  plugins: [],
};

export default config;
