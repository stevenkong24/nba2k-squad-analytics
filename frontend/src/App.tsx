import {
  QueryClient,
  QueryClientProvider,
  useQuery,
} from "@tanstack/react-query";
import { useState, type ReactNode } from "react";
import { Navigate, Route, Routes } from "react-router";

import { api, type List, type Squad } from "./api/client";
import { Shell } from "./components/Shell";
import { Failure, Loading, Notice } from "./components/states";
import { BuildsPage } from "./pages/builds/BuildsPage";
import { EditBuild, NewBuild } from "./pages/builds/BuildForm";
import { ReviewBuild } from "./pages/builds/ReviewBuild";
import { BuildPage } from "./pages/builds/BuildPage";
import { ComparePage } from "./pages/compare/ComparePage";
import { DefencePage } from "./pages/defence/DefencePage";
import { RecordsPage } from "./pages/records/RecordsPage";
import { LineupPage } from "./pages/lineups/LineupPage";
import { LineupsPage } from "./pages/lineups/LineupsPage";
import { OptimiserPage } from "./pages/optimiser/OptimiserPage";
import { OverviewPage } from "./pages/overview/OverviewPage";
import { ResultsPage } from "./pages/results/ResultsPage";
import { PlayerPage } from "./pages/players/PlayerPage";
import { UploadBuild } from "./pages/builds/UploadBuild";
import { CorrectGame } from "./pages/games/CorrectGame";
import { GamePage } from "./pages/games/GamePage";
import { GamesPage } from "./pages/games/GamesPage";
import { ImportPage } from "./pages/import/ImportPage";
import { ReviewGame } from "./pages/import/ReviewGame";
import { PlayersPage } from "./pages/players/PlayersPage";
import { SessionPage } from "./pages/sessions/SessionPage";
import { SessionsPage } from "./pages/sessions/SessionsPage";
import { PlayerWrapped, SquadWrapped } from "./pages/wrapped/WrappedPage";
import { CreateSquad } from "./pages/setup/CreateSquad";
import { SettingsPage } from "./pages/settings/SettingsPage";
import { Gate } from "./published/Gate";
import { readOnly } from "./published/mode";
import { sections, type SectionPath } from "./sections";

/** The page of each section. */
const pages: Record<SectionPath, ReactNode> = {
  "": <OverviewPage />,
  results: <ResultsPage />,
  lineups: <LineupsPage />,
  defence: <DefencePage />,
  records: <RecordsPage />,
  optimiser: <OptimiserPage />,
  players: <PlayersPage />,
  builds: <BuildsPage />,
  games: <GamesPage />,
  import: <ImportPage />,
  settings: <SettingsPage />,
};

export function App() {
  // Retrying is the person's choice: each failure offers a button.
  const [queries] = useState(
    () => new QueryClient({ defaultOptions: { queries: { retry: false } } }),
  );
  return (
    <QueryClientProvider client={queries}>
      {readOnly ? (
        <Gate>
          <Pages />
        </Gate>
      ) : (
        <Pages />
      )}
    </QueryClientProvider>
  );
}

function Pages() {
  const squads = useQuery({
    queryKey: ["squads"],
    queryFn: ({ signal }) => api<List<Squad>>("/squads?limit=100", { signal }),
  });
  const outside = "mx-auto max-w-7xl px-4 sm:px-6";
  if (squads.isPending)
    return (
      <main className={outside}>
        <Loading what="your squads" />
      </main>
    );
  if (squads.isError)
    return (
      <main className={outside}>
        <Failure error={squads.error} onRetry={() => void squads.refetch()} />
      </main>
    );
  const first = squads.data.items[0];
  if (!first)
    return (
      <main className={outside}>
        <CreateSquad />
      </main>
    );
  return (
    <Routes>
      <Route
        path="/"
        element={<Navigate to={`/squads/${first.id}`} replace />}
      />
      <Route
        path="/squads/:squadId"
        element={<Shell squads={squads.data.items} />}
      >
        {sections.map(({ path }) => (
          <Route key={path} path={path} element={pages[path]} />
        ))}
        <Route path="players/:playerId" element={<PlayerPage />} />
        <Route path="builds/:buildId" element={<BuildPage />} />
        <Route path="lineups/:lineupId" element={<LineupPage />} />
        <Route path="compare" element={<ComparePage />} />
        <Route path="games/:gameId" element={<GamePage />} />
        <Route path="wrapped" element={<SquadWrapped />} />
        <Route path="wrapped/:playerId" element={<PlayerWrapped />} />
        <Route path="sessions" element={<SessionsPage />} />
        <Route path="sessions/:sessionId" element={<SessionPage />} />
        {!readOnly && (
          <>
            <Route path="games/:gameId/correct" element={<CorrectGame />} />
            <Route path="import/:ingestionId" element={<ReviewGame />} />
            <Route path="builds/new" element={<NewBuild />} />
            <Route path="builds/import" element={<UploadBuild />} />
            <Route
              path="builds/import/:ingestionId"
              element={<ReviewBuild />}
            />
            <Route path="builds/:buildId/edit" element={<EditBuild />} />
          </>
        )}
        <Route path="*" element={<NotFound />} />
      </Route>
      <Route
        path="*"
        element={
          <main className={outside}>
            <NotFound />
          </main>
        }
      />
    </Routes>
  );
}

function NotFound() {
  return (
    <Notice title="Page not found">
      Nothing lives at this address. Use the menu, or go back.
    </Notice>
  );
}
