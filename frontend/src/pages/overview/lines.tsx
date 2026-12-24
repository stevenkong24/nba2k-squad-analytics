import type { UseQueryResult } from "@tanstack/react-query";

import { useReports, type Point, type Report } from "../../api/analytics";
import { SmallLine } from "../../components/SmallLine";

type Line = UseQueryResult<Report<{ points: Point[] }>>;

/** The trends behind some small lines. */
export const useLines = (
  subjects: { subject: string; id: string; metric: string }[],
) =>
  useReports<{ points: Point[] }>(
    "trends",
    subjects.map((s) => ({ ...s, bucket: "game" })),
  );

/** Each of the last ten games, oldest first. */
export const lastTen = (line?: Line) =>
  line?.data?.data.points.slice(-10).map((p) => p.metric.value) ?? [];

/** Its number is already on the page, so a line that is missing says so without an alarm. */
export function LastTen({
  line,
  within,
}: {
  line: Line | undefined;
  within?: (number | null)[];
}) {
  if (line?.error && !line.data)
    return <span className="text-note text-quiet">The line didn't load.</span>;
  const values = lastTen(line);
  return (
    <div className="h-8">
      <SmallLine values={values} within={within ?? values} />
    </div>
  );
}
