import { render } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { vi } from "vitest";

import { App } from "./App";

export const problem = (status: number, body: object) =>
  new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/problem+json" },
  });

/** What analytics answer before the first game. */
export const noReport = {
  names: { players: {}, builds: {} },
  data: { items: [], total: 0 },
};

/** Opens a page on a server that gives these answers and remembers what was sent to it. */
export function open(path: string, answers: Record<string, () => unknown>) {
  const sent: { request: string; body: unknown }[] = [];
  vi.stubGlobal("fetch", (url: string, init: RequestInit) => {
    const request = `${init.method ?? "GET"} ${url.replace("/api/v1", "").replace(/\?.*/, "")}`;
    const body: unknown =
      typeof init.body === "string" ? JSON.parse(init.body) : init.body;
    sent.push({ request, body });
    const standard: Record<string, () => unknown> = {
      "GET /squads": () => ({ items: [{ id: "s", name: "Squad" }] }),
      "GET /squads/s/members": () => ({
        items: [
          { player_id: "1", display_name: "Ayo" },
          { player_id: "2", display_name: "Bea" },
        ],
      }),
      "GET /squads/s/games/g/assignments": () => ({
        game_revision: 1,
        defenders: [],
      }),
      "GET /squads/s/analytics/games/g/story": () => ({
        names: { players: {}, builds: {} },
        data: { sentences: [], best: [] },
      }),
      "GET /squads/s/analytics/consistency": () => noReport,
      "GET /squads/s/analytics/closeness": () => ({
        names: { players: {}, builds: {} },
        data: { limit: 5, team: null, players: [], ended_early_games: 0 },
      }),
      "GET /squads/s/analytics/session_order": () => ({
        names: { players: {}, builds: {} },
        data: { items: [], undated_games: 0 },
      }),
      "GET /squads/s/analytics/balance": () => ({
        names: { players: {}, builds: {} },
        data: {
          limit: 0.4,
          balanced: { record: { games: 0 }, metrics: {} },
          top_heavy: { record: { games: 0 }, metrics: {} },
          left_out_games: 0,
        },
      }),
      "GET /squads/s/analytics/goals": () => ({
        names: { players: {}, builds: {} },
        data: {
          items: [],
          needed: 5,
          wins: 0,
          losses: 0,
          guest_games: 0,
          ended_early_games: 0,
        },
      }),
      "GET /squads/s/analytics/wrapped": () => ({
        names: { players: {}, builds: {} },
        data: { end: "2027-01-15T16:00:00Z", squad: { games: 0 }, players: [] },
      }),
      "GET /squads/s/analytics/careers": () => noReport,
      "GET /squads/s/analytics/awards": () => noReport,
      "GET /squads/s/analytics/players": () => noReport,
      "GET /squads/s/analytics/builds": () => noReport,
      "GET /squads/s/analytics/ratings": () => noReport,
      "GET /squads/s/ingestions": () => ({ items: [], total: 0 }),
    };
    const answer = (answers[request] ?? standard[request])?.();
    return Promise.resolve(
      answer instanceof Response ? answer : Response.json(answer ?? {}),
    );
  });
  render(
    <MemoryRouter initialEntries={[`/squads/s${path}`]}>
      <App />
    </MemoryRouter>,
  );
  return sent;
}
