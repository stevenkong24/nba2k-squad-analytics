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
import { publishedAt } from "../../published/answers";
import { readOnly } from "../../published/mode";
import { playerCards, squadCards } from "./cards";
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
  const story = cards(data, names);
  // The published copy knows only the games up to when it was published.
  const seen = readOnly
    ? new Date(publishedAt() ?? 0)
    : new Date(query.dataUpdatedAt);
  const end = new Date(data.end);
  const heading = `${of(names)}: the season${seen < end ? " so far" : ""}`;
  if (story.length === 0)
    return (
      <>
        <title>{`${heading} – NBA 2K Squad Analytics`}</title>
        <Notice title="No story yet">
          <p>
            No games with a date were played this season. It ends on{" "}
            {end.toLocaleString(undefined, {
              dateStyle: "long",
              timeStyle: "short",
            })}
            .
          </p>
          {back}
        </Notice>
      </>
    );
  return (
    <div className="flex min-h-[calc(100dvh-8.5rem)] flex-col">
      <title>{`${heading} – NBA 2K Squad Analytics`}</title>
      <div className="flex min-h-11 flex-wrap items-center justify-between gap-x-4 pb-2">
        <h1 className="text-section">{heading}</h1>
        {back}
      </div>
      <Story cards={story} />
    </div>
  );
}
