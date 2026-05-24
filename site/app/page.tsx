import { LandingMotion } from "@/components/LandingMotion";
import { CopyCommand } from "@/components/CopyCommand";
import { FaqTabs } from "@/components/FaqTabs";
import { CustomCursor } from "@/components/CustomCursor";
import { CommandTabs } from "@/components/CommandTabs";

const rows = [
  ["frontend", "npm run dev", "3", "3 mins ago"],
  ["test", "go test ./...", "12", "1 hour ago"],
  ["build", "npm run build", "8", "yesterday"],
  ["logs", "tail -f ./storage/app.log", "5", "2 days ago"],
  ["ship", "goreleaser release --clean", "2", "last week"],
];

const faqs = [
  {
    q: "Where does ctash store commands?",
    a: "In a local JSON vault under your user config directory. Set CTASH_CONFIG_DIR when you want a separate vault.",
  },
  {
    q: "Does ctash sync commands?",
    a: "No. It is intentionally offline, small, and local-first.",
  },
  {
    q: "Can I install it with Homebrew?",
    a: "Yes. ctash is distributed through a public Homebrew tap.",
  },
];

const installCommand = "brew install divyanshu0469/tap/ctash";

const commandTabs = [
  {
    keyName: "ctash",
    label: "Open the picker.",
    body: "Run ctash with no arguments to choose and apply a saved command.",
  },
  {
    keyName: "create",
    label: "Save commands once.",
    body: "Create interactively, auto-index a command, or save a named key.",
  },
  {
    keyName: "list",
    label: "Open the command list.",
    body: "Launch the same picker view for searching and applying entries.",
  },
  {
    keyName: "apply",
    label: "Run the selected entry.",
    body: "Open the picker or run a named stash directly with ctash apply key.",
  },
  {
    keyName: "drop",
    label: "Delete old entries.",
    body: "Open the delete picker or remove a named stash with ctash drop key.",
  },
];

function macTerminal() {
  return (
    <section className="flex h-full w-full flex-col overflow-hidden rounded-2xl border border-[#5f615c] bg-[#20211f] shadow-[0_28px_80px_rgba(47,45,43,0.14)]">
      <div className="flex h-12 shrink-0 items-center gap-3 border-b border-[#343631] bg-[#292b27] px-4">
        <div className="flex gap-2">
          <span className="size-3 rounded-full bg-[#ff5f57]" />
          <span className="size-3 rounded-full bg-[#ffbd2e]" />
          <span className="size-3 rounded-full bg-[#28c840]" />
        </div>
        <p className="min-w-0 truncate text-sm font-bold text-[#b7b8b2]">
          Personal - ctash - 89x27
        </p>
      </div>

      <div className="flex min-h-0 w-full flex-1 flex-col bg-[#1f1f1f] p-3 font-mono text-[10px] font-bold leading-[1.45] text-[#f5f3d4] sm:p-5 sm:text-[clamp(8px,0.82vw,13px)]">
        <div className="mb-4 flex gap-3 sm:mb-5 sm:gap-5">
          <div className="relative w-[38%] rounded-[6px] border border-[#f5f3d4] px-3 py-3 sm:w-[32%] sm:px-4">
            <span className="absolute -top-[0.75em] left-3 bg-[#1f1f1f] px-2 leading-none text-[#f5f3d4]">
              PWD
            </span>
            <p className="overflow-hidden text-ellipsis whitespace-nowrap text-right text-white" dir="rtl">
              <span dir="ltr">/Users/demo/workspace/product-app</span>
            </p>
          </div>

          <div className="relative flex-1 rounded-[6px] border border-[#595b59] px-3 py-3 text-[#7d7d7d] sm:px-4">
            <span className="absolute -top-[0.75em] left-3 bg-[#1f1f1f] px-2 leading-none">
              Search
            </span>
            <p className="truncate">type to search commands</p>
          </div>
        </div>

        <div className="relative flex min-h-0 flex-1 flex-col rounded-[6px] border border-red px-3 pb-3 pt-5 sm:px-4 sm:pb-4">
          <span className="absolute -top-[0.75em] left-3 bg-[#1f1f1f] px-2 leading-none text-red">
            Command list
          </span>

          <div className="grid grid-cols-[0.24fr_0.5fr_0.1fr_0.16fr] gap-2 text-[#f5f3d4] sm:gap-3">
            <span>Key</span>
            <span className="border-l border-[#6b6d68] pl-2 sm:pl-4">Command</span>
            <span className="border-l border-[#6b6d68] pl-2 sm:pl-4">Uses</span>
            <span className="border-l border-[#6b6d68] pl-2 sm:pl-4">Last used</span>
          </div>
          <div className="my-3 h-px bg-[#6b6d68]" />
          <div className="space-y-2">
            {rows.map((row, index) => (
              <div
                key={row[0]}
                className={`grid grid-cols-[0.24fr_0.5fr_0.1fr_0.16fr] gap-2 sm:gap-3 ${
                  index === 0 ? "text-red" : "text-[#f5f3d4]"
                }`}
              >
                <span className="truncate">
                  {index === 0 ? `> ${row[0]}` : `  ${row[0]}`}
                </span>
                <span className="truncate border-l border-[#6b6d68] pl-2 sm:pl-4">
                  {row[1]}
                </span>
                <span className="border-l border-[#6b6d68] pl-2 sm:pl-4">{row[2]}</span>
                <span className="truncate border-l border-[#6b6d68] pl-2 sm:pl-4">
                  {row[3]}
                </span>
              </div>
            ))}
          </div>
        </div>

        <div className="mt-4 flex flex-wrap gap-x-3 gap-y-1 text-[#f5f3d4]">
          <span>Actions:</span>
          <span className="text-[#5f8fbf]">/</span>
          <span>- search</span>
          <span>|</span>
          <span className="text-[#5f8fbf]">↑/↓</span>
          <span>- navigate</span>
          <span>|</span>
          <span className="text-[#5f8fbf]">enter</span>
          <span>- apply</span>
          <span>|</span>
          <span className="text-[#5f8fbf]">x</span>
          <span>- delete</span>
          <span>|</span>
          <span className="text-[#5f8fbf]">esc</span>
          <span>- back/exit</span>
        </div>
      </div>
    </section>
  );
}

export default function Home() {
  return (
    <main className="relative flex justify-center">
      <CustomCursor />
      <div className="flex w-full flex-col gap-8 px-4 py-4 md:w-4/5 md:flex-row md:justify-center md:gap-5 md:px-0 md:py-0">
        <div className="w-full md:sticky md:top-0 md:h-screen md:w-1/2 md:self-start">
          <div className="flex h-[18vh] min-h-28 w-full items-center justify-center md:h-1/5 md:min-h-0">
            <h1 className="w-full text-center whitespace-nowrap text-[clamp(4rem,22vw,7rem)] font-black leading-[0.82] tracking-normal md:text-[clamp(3.75rem,9vw,8rem)]">
              ctash
            </h1>
          </div>
          <div className="flex w-full flex-col gap-4 pb-2 md:h-4/5 md:gap-5 md:pb-5">
            <div className="h-[58vh] min-h-[440px] w-full md:h-4/5 md:min-h-0">
              {macTerminal()}
            </div>
            <div className="flex h-24 w-full items-stretch gap-4 md:h-1/5">
              <a
                data-external-zone
                className="grid aspect-square h-full shrink-0 place-items-center rounded-2xl border border-[#5f615c] bg-[#20211f] text-beige-light transition hover:border-beige hover:text-beige"
                href="https://github.com/divyanshu0469/ctash"
                aria-label="Open ctash on GitHub"
              >
                <svg
                  className="size-8"
                  viewBox="0 0 24 24"
                  fill="currentColor"
                  aria-hidden="true"
                >
                  <path d="M12 .5C5.65.5.5 5.65.5 12c0 5.08 3.29 9.39 7.86 10.91.58.1.79-.25.79-.56v-2.17c-3.2.7-3.87-1.36-3.87-1.36-.52-1.33-1.28-1.68-1.28-1.68-1.05-.72.08-.7.08-.7 1.16.08 1.77 1.19 1.77 1.19 1.03 1.76 2.7 1.25 3.36.96.1-.75.4-1.25.73-1.54-2.55-.29-5.23-1.28-5.23-5.68 0-1.25.45-2.28 1.18-3.08-.12-.29-.51-1.46.11-3.04 0 0 .97-.31 3.16 1.18a10.9 10.9 0 0 1 5.75 0c2.19-1.49 3.15-1.18 3.15-1.18.63 1.58.24 2.75.12 3.04.74.8 1.18 1.83 1.18 3.08 0 4.42-2.69 5.39-5.25 5.67.41.36.78 1.06.78 2.14v3.17c0 .31.21.67.8.56A11.51 11.51 0 0 0 23.5 12C23.5 5.65 18.35.5 12 .5Z" />
                </svg>
              </a>
              <CopyCommand command={installCommand} />
            </div>
          </div>
        </div>
        <div className="flex w-full flex-col gap-6 pb-10 md:w-1/2 md:px-10 md:pb-16 md:pt-[20vh]">
          <section className="flex flex-col justify-start">
            <p className="mb-4 font-mono text-xs uppercase tracking-[0.24em] text-red">
              command memory for your shell
            </p>
            <h2 className="text-4xl font-black leading-[0.98] tracking-normal text-ink md:text-5xl">
              Tired of{" "}
              <kbd className="inline-flex translate-y-[-0.08em] items-center rounded-[6px] border border-line bg-beige-soft px-2 py-1 font-mono text-[0.48em] leading-none text-ink shadow-[inset_0_-2px_0_rgba(47,45,43,0.12)]">
                ctrl
              </kbd>{" "}
              <span
                aria-hidden="true"
                className="inline-flex translate-y-[-0.08em] px-1 font-mono text-[0.48em] leading-none text-muted"
              >
                +
              </span>{" "}
              <kbd className="inline-flex translate-y-[-0.08em] items-center rounded-[6px] border border-line bg-beige-soft px-2 py-1 font-mono text-[0.48em] leading-none text-ink shadow-[inset_0_-2px_0_rgba(47,45,43,0.12)]">
                r
              </kbd>{" "}
              or{" "}
              <span aria-label="up and down arrows" className="inline-flex align-baseline">
                ↑↓
              </span>{" "}
              for the same command you use every day?
            </h2>
            <p className="mt-5 text-lg leading-7 text-muted">
              ctash is a small offline command stash for developers. Keep
              repeated one-line commands in a local vault, search them from a
              terminal picker, and apply the selected command without digging
              through shell history.
            </p>
          </section>

          <section className="flex flex-col justify-start">
            <CommandTabs items={commandTabs} />
          </section>

          <section className="flex flex-col justify-start">
            <FaqTabs items={faqs} />
          </section>
        </div>
      </div>
    </main>
  );
}
