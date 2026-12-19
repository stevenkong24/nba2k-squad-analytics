import { useQuery } from "@tanstack/react-query";

import {
  api,
  type Attribute,
  type Build,
  type List,
  type Member,
} from "../../api/client";

export const edition = "nba2k27"; // the only edition this version supports

export const useMembers = (squadId: string) =>
  useQuery({
    queryKey: ["members", squadId],
    queryFn: ({ signal }) =>
      api<List<Member>>(`/squads/${squadId}/members?limit=100`, { signal }),
  });

export const useAttributes = (edition: string) =>
  useQuery({
    queryKey: ["attributes", edition],
    queryFn: ({ signal }) =>
      api<List<Attribute>>(`/editions/${edition}/attributes`, { signal }),
    staleTime: Infinity,
  });

export type SquadBuild = Build & { player: string };

/** Every build of the squad's members, archived ones too. */
// shortcut: at most 100 builds for each player, add paging when somebody has more.
export const useBuilds = (squadId: string) =>
  useQuery({
    queryKey: ["builds", squadId],
    queryFn: async ({ signal }) => {
      const members = await api<List<Member>>(
        `/squads/${squadId}/members?limit=100`,
        { signal },
      );
      const rows = await Promise.all(
        members.items.map(async (m) => {
          const { items } = await api<List<Build>>(
            `/players/${m.player_id}/builds?include_archived=true&limit=100`,
            { signal },
          );
          return items.map((b): SquadBuild => ({
            ...b,
            player: m.display_name,
          }));
        }),
      );
      return rows.flat();
    },
  });
