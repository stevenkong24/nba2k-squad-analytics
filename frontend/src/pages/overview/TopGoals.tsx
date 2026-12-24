import { useReport, type Goals } from "../../api/analytics";
import { SquadLink } from "../../components/analytics";
import { wins } from "../../components/Record";
import { Section } from "../../components/Section";
import { goalLabel, Waiting } from "../results/Goals";

const looks = {
  met: "bg-win",
  missed: "border-2 border-loss",
  unknown: "border border-dashed border-control",
};

/** Up to three goals. The API lists the squad's own before the automatic ones. */
export function TopGoals() {
  const query = useReport<Goals>("goals");
  return (
    <Section
      title="Goals"
      note="What happened together, not what caused it. Filled is a game that met the goal, newest on the right."
      query={query}
    >
      {({ data }) => (
        <>
          {data.items.length === 0 && <Waiting data={data} />}
          <ul>
            {data.items.slice(0, 3).map((g) => (
              <li key={g.id} className="border-t border-line py-2">
                <div className="flex flex-wrap items-center justify-between gap-x-4 gap-y-1">
                  <h3 className="font-semibold">{goalLabel(g)}</h3>
                  <ol aria-label="Last games" className="flex gap-1">
                    {g.last.toReversed().map((game) => {
                      const state =
                        game.met === null
                          ? "unknown"
                          : game.met
                            ? "met"
                            : "missed";
                      return (
                        <li
                          key={game.game_id}
                          className={`size-3.5 rounded-mark ${looks[state]}`}
                        >
                          <span className="sr-only">
                            {state === "unknown"
                              ? "Not recorded"
                              : state === "met"
                                ? "Met"
                                : "Missed"}
                          </span>
                        </li>
                      );
                    })}
                  </ol>
                </div>
                <p className="text-quiet tabular-nums">
                  {wins(g.when_met)} when you do, {wins(g.when_missed)} when you
                  don't
                </p>
              </li>
            ))}
          </ul>
          <SquadLink to="results?view=goals">All goals</SquadLink>
        </>
      )}
    </Section>
  );
}
