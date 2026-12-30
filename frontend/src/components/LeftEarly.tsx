import type { LeftEarly } from "../api/client";

export const leftEarlyLabels: Record<LeftEarly, string> = {
  graded_out: "Graded out",
  fouled_out: "Fouled out",
};

export const leftEarlyOptions = Object.entries(leftEarlyLabels).map(
  ([value, label]) => ({ value, label }),
);

export const isLeftEarly = (value: unknown): value is LeftEarly =>
  typeof value === "string" && Object.hasOwn(leftEarlyLabels, value);

/** Says that a player did not finish the game, and nothing when they did. */
export function LeftEarlyMark({ reason }: { reason?: LeftEarly | null }) {
  return reason ? (
    <span className="block text-note font-semibold whitespace-nowrap text-loss">
      {leftEarlyLabels[reason]}
    </span>
  ) : null;
}
