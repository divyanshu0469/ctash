import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "ctash - command stash for your terminal",
  description:
    "ctash is a small offline command stash with an interactive terminal picker for repeated shell commands.",
  icons: {
    icon: "/icon.svg",
  },
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  );
}
