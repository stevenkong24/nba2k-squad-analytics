type Spot = [x: number, y: number];

/** Where each position usually stands, as percentages of the drawn half-court. */
const spots: Record<string, Spot> = {
  PG: [50, 12],
  SG: [82, 36],
  SF: [18, 36],
  PF: [25, 74],
  C: [66, 78],
};

export type CourtMember = {
  key: string;
  position: string;
  name: string;
  detail: string;
  note?: string | undefined;
};

/** NBA half-court markings at 10 units per foot, cut off just above the three-point line. */
function Floor() {
  return (
    <svg
      viewBox="0 0 500 380"
      aria-hidden="true"
      className="block w-full"
      fill="none"
    >
      <defs>
        <pattern
          id="planks"
          width="18"
          height="140"
          patternUnits="userSpaceOnUse"
        >
          <path
            d="M0 0V140M9 0V140M0 40H9M9 110H18"
            stroke="var(--color-floor-seam)"
          />
        </pattern>
      </defs>
      <path d="M0 0H500V380H0Z" fill="var(--color-floor)" />
      <path d="M0 0H500V380H0Z" fill="url(#planks)" />
      <path d="M170 190H330V380H170Z" fill="var(--color-floor-paint)" />
      <g stroke="var(--color-floor-line)" strokeWidth="3">
        <path d="M1.5 0V378.5H498.5V0" />
        <path d="M30 380V238A237.5 237.5 0 0 1 470 238V380" />
        <path d="M170 380V190H330V380M190 190A60 60 0 0 1 310 190" />
        <path d="M190 190A60 60 0 0 0 310 190" strokeDasharray="12 10" />
        <path d="M210 327.5A40 40 0 0 1 290 327.5M220 340H280" />
        <circle cx="250" cy="327.5" r="8" />
      </g>
    </svg>
  );
}

/** A lineup on the floor. The fifth spot is shown only when the caller knows that the AI player fills it. */
export function Court({
  members,
  ai = false,
}: {
  members: CourtMember[];
  ai?: boolean;
}) {
  const free = Object.keys(spots).filter(
    (p) => !members.some((m) => m.position === p),
  );
  const open = ai && members.length === 4 ? free[0] : undefined;
  const taken = new Set<string>();
  const place = (position: string): Spot => {
    // Two people at one position: the second stands in a free spot and still carries the position played.
    const spot = taken.has(position)
      ? (free.filter((p) => p !== open && !taken.has(p))[0] ?? position)
      : position;
    taken.add(spot);
    return spots[spot] ?? [50, 50];
  };
  const placed = members.map((m) => ({ ...m, at: place(m.position) }));
  const box =
    "absolute w-24 -translate-1/2 rounded-control px-2 py-1.5 transition-[left,top] duration-300 ease-out sm:w-38 sm:px-3 sm:py-2";
  return (
    <div className="relative overflow-hidden rounded-control border border-line">
      <Floor />
      {members.length > 0 && (
        <ul aria-label="Lineup on the court">
          {placed
            // A stable order lets each player slide to the new spot.
            .toSorted((a, b) => a.key.localeCompare(b.key))
            .map((m) => (
              <li
                key={m.key}
                className={`${box} border-l-2 border-accent bg-ground`}
                style={{ left: `${m.at[0]}%`, top: `${m.at[1]}%` }}
              >
                <span className="flex items-baseline justify-between gap-2 figure text-section leading-none sm:text-title">
                  <span className="truncate">{m.name}</span>{" "}
                  <span className="text-accent">{m.position}</span>
                </span>
                <span className="mt-1 block truncate text-note leading-tight [font-stretch:75%]">
                  {m.detail}
                </span>
                {m.note && (
                  <span className="hidden text-note text-quiet sm:block">
                    {m.note}
                  </span>
                )}
              </li>
            ))}
          {open && spots[open] && (
            <li
              className={`${box} border-2 border-dashed border-control bg-floor text-note leading-tight font-medium`}
              style={{ left: `${spots[open][0]}%`, top: `${spots[open][1]}%` }}
            >
              <span className="flex justify-between gap-2 font-bold">
                AI Player <span>{open}</span>
              </span>
              <span className="hidden sm:block">Left out of squad totals</span>
            </li>
          )}
        </ul>
      )}
    </div>
  );
}
