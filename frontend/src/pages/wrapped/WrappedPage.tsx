import type { ReactNode } from "react";
import { useOutletContext, useParams } from "react-router";

import {
  playerName,
  useReport,
  type Names,
  type Wrapped,
} from "../../api/analytics";
import type { Squad } from "../../api/client";
import { SquadLink } from "../../components/analytics";
import { Failure, Loading, Notice } from "../../components/states";
import { playerCards, squadCards } from "./cards";
import { isOver } from "./season";
import { Story, type Card } from "./Story";

export function SquadWrapped() {
  const squad = useOutletContext<Squad>();
  return (
    <Page
      of={() => squad.name}
      cards={(data, names) =>
        data.squad.games === 0 ? [] : squadCards(data, names)
      }
    />
  );
}

export function PlayerWrapped() {
  const { playerId = "" } = useParams();
  return (
    <Page
      key={playerId} // each story starts at its first card
      of={(names) => playerName(names, playerId)}
      cards={(data, names) => {
        const player = data.players.find((p) => p.player_id === playerId);
        return player ? playerCards(player, names) : [];
      }}
      back={<SquadLink to="wrapped">The squad's story</SquadLink>}
    />
  );
}

function Page({
  of,
  cards,
  back,
}: {
  of: (names: Names) => string;
  cards: (data: Wrapped, names: Names) => Card[];
  back?: ReactNode;
}) {
  const query = useReport<Wrapped>("wrapped");
  if (!query.data)
    return (
      <>
        <title>Season Wrapped – NBA 2K Squad Analytics</title>
        {query.error ? (
          <Failure error={query.error} onRetry={() => void query.refetch()} />
        ) : (
          <Loading what="the season" />
        )}
      </>
    );
  const { data, names } = query.data;
  const end = new Date(data.end).toLocaleString(undefined, {
    dateStyle: "long",
    timeStyle: "short",
  });
  if (!isOver(data.end, query.dataUpdatedAt))
    return (
      <>
        <title>Season Wrapped – NBA 2K Squad Analytics</title>
        <Notice title="Not yet">
          <p>Season Wrapped opens when the season ends, on {end}.</p>
        </Notice>
      </>
    );
  const story = cards(data, names);
  const heading = `${of(names)}: the season`;
  if (story.length === 0)
    return (
      <>
        <title>{`${heading} – NBA 2K Squad Analytics`}</title>
        <Notice title="No story yet">
          <p>
            No games with a date were played this season. It ended on {end}.
          </p>
          {back}
        </Notice>
      </>
    );
  return (
    <div className="flex min-h-[calc(100dvh-8.5rem)] flex-col pt-4 lg:min-h-[calc(100dvh-2.5rem)]">
      <title>{`${heading} – NBA 2K Squad Analytics`}</title>
      <div className="flex min-h-11 flex-wrap items-center justify-between gap-x-4 pb-2">
        <h1 className="text-section">{heading}</h1>
        {back}
      </div>
      <Story cards={story} />
    </div>
  );
}
