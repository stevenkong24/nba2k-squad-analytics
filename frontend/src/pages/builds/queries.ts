import { useQuery } from "@tanstack/react-query";

import { api, type Attribute, type List, type Member } from "../../api/client";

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
