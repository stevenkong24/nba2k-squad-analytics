import { readOnly } from "./published/mode";

const all = [
  { path: "", label: "Overview" },
  { path: "players", label: "Players" },
  { path: "builds", label: "Builds" },
  { path: "games", label: "Games" },
  { path: "results", label: "Results" },
  { path: "lineups", label: "Lineups" },
  { path: "defence", label: "Defence" },
  { path: "records", label: "Records" },
  { path: "optimiser", label: "Optimiser" },
  { path: "import", label: "Import" },
  { path: "settings", label: "Settings" },
] as const;

const needServer: SectionPath[] = ["optimiser", "import", "settings"];

/** The navigation, in order. The path is relative to the squad. */
export const sections = all.filter(
  ({ path }) => !readOnly || !needServer.includes(path),
);

export type SectionPath = (typeof all)[number]["path"];
