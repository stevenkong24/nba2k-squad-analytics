import { useReport, type Session, type Sessions } from "../../api/analytics";
import { SquadLink } from "../../components/analytics";
import { DateRange, useDated } from "../../components/DateRange";
import { Failure, Loading } from "../../components/states";
import { Table } from "../../components/Table";
import { gamesLabel } from "../../components/WinRange";
import { sessionTitle, times } from "./parts";

/** Every evening the squad played, newest first. */
export function SessionsPage() {
  const query = useReport<Sessions>("sessions");
  const dated = useDated();
  return (
    <div className="py-6">
      <title>Sessions – NBA 2K Squad Analytics</title>
      <h1 className="text-title">Sessions</h1>
      <p className="mt-1 mb-4 max-w-prose text-quiet">
        Games played less than 4 hours apart belong to one session, also past
        midnight.
      </p>
      <DateRange />
      <div className="mt-4">
        {query.data ? (
          <>
            {query.data.data.items.length === 0 ? (
              <p className="border-t border-line py-6 text-quiet">
                {dated ? "No sessions in these dates." : "No sessions yet."}
              </p>
            ) : (
              <Table<Session>
                label="Sessions"
                rows={query.data.data.items}
                rowKey={(s) => s.id}
                columns={[
                  {
                    key: "session",
                    label: "Session",
                    cell: (s) => (
                      <SquadLink to={`sessions/${s.id}`}>
                        {sessionTitle(s)}
                      </SquadLink>
                    ),
                  },
                  { key: "times", label: "First and last game", cell: times },
                  {
                    key: "games",
                    label: "Games",
                    numeric: true,
                    cell: (s) => s.games,
                  },
                  {
                    key: "record",
                    label: "Won–lost",
                    numeric: true,
                    cell: (s) => `${s.wins}–${s.losses}`,
                  },
                ]}
              />
            )}
            {query.data.data.undated_games > 0 && (
              <p className="mt-2 text-note text-quiet">
                {gamesLabel(query.data.data.undated_games)} without a date{" "}
                {query.data.data.undated_games === 1 ? "is" : "are"} in no
                session.
              </p>
            )}
          </>
        ) : query.error ? (
          <Failure error={query.error} onRetry={() => void query.refetch()} />
        ) : (
          <Loading what="the sessions" />
        )}
      </div>
    </div>
  );
}
