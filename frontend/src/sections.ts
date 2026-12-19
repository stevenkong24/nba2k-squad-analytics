/** The navigation, in order. The path is relative to the squad. */
export const sections = [
  { path: "", label: "Overview" },
  { path: "players", label: "Players" },
  { path: "builds", label: "Builds" },
  { path: "games", label: "Games" },
  { path: "lineups", label: "Lineups" },
  { path: "defence", label: "Defence" },
  { path: "optimiser", label: "Optimiser" },
  { path: "import", label: "Import" },
  { path: "settings", label: "Settings" },
] as const;

export type SectionPath = (typeof sections)[number]["path"];
