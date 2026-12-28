import type { SectionPath } from "../sections";

/** One set, drawn on a grid of 20 with a single line width. */
const shapes: Record<SectionPath, string> = {
  "": "M3 10a7 7 0 1 1 14 0M10 10l3.5-3.5M3 14h14",
  players:
    "M10 9a3 3 0 1 0 0-6 3 3 0 0 0 0 6M4 17v-1a4 4 0 0 1 4-4h4a4 4 0 0 1 4 4v1",
  builds: "M4 5h12M4 10h12M4 15h12M13 3v4M7 8v4M11 13v4",
  games: "M3 4h14v12H3zM10 4v12M6 9v2M14 9v2",
  results: "M3 17h14M5 17v-5M10 17V4M15 17V9",
  lineups: "M3 3h14v14H3zM7 17v-6h6v6M7 11a3 3 0 0 1 6 0",
  defence: "M10 3l6 2v5c0 3.5-2.5 6-6 7-3.5-1-6-3.5-6-7V5z",
  records:
    "M6 3h8v5a4 4 0 0 1-8 0zM6 5H3a3 3 0 0 0 3 4M14 5h3a3 3 0 0 1-3 4M10 12v5M6 17h8",
  optimiser: "M10 3v3M10 14v3M3 10h3M14 10h3M10 14a4 4 0 1 0 0-8 4 4 0 0 0 0 8",
  import: "M10 13V3M6 7l4-4 4 4M3 13v4h14v-4",
  settings:
    "M10 13a3 3 0 1 0 0-6 3 3 0 0 0 0 6M10 2v2M10 16v2M2 10h2M16 10h2M4.3 4.3l1.5 1.5M14.2 14.2l1.5 1.5M4.3 15.7l1.5-1.5M14.2 5.8l1.5-1.5",
};

/** The mark of a section. It always stands beside the section's name, so a screen reader skips it. */
export const Icon = ({ name }: { name: SectionPath }) => (
  <svg
    aria-hidden="true"
    viewBox="0 0 20 20"
    className="size-5 shrink-0"
    fill="none"
    stroke="currentColor"
    strokeWidth="1.5"
    strokeLinecap="round"
    strokeLinejoin="round"
  >
    <path d={shapes[name]} />
  </svg>
);
