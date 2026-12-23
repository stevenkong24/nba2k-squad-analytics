import { useEffect, useRef, useState, type ReactNode } from "react";

import { Button } from "../../components/Button";

export type Card = {
  title: string;
  /** What the card is about, in very large type. */
  figure: string;
  result?: "win" | "loss";
  body: ReactNode;
};

/** One card at a time, moved only by the person: with the buttons, the arrow keys or a swipe. */
export function Story({ cards }: { cards: Card[] }) {
  const [{ at, back }, setPlace] = useState({ at: 0, back: false });
  const touch = useRef<{ x: number; y: number } | null>(null);
  const last = cards.length - 1;
  const move = (by: number) =>
    setPlace((p) => ({
      at: Math.min(last, Math.max(0, p.at + by)),
      back: by < 0,
    }));

  useEffect(() => {
    const press = (e: KeyboardEvent) => {
      if (e.altKey || e.ctrlKey || e.metaKey || e.shiftKey) return;
      if (e.target instanceof HTMLSelectElement) return; // the keys choose a squad there
      const by = { ArrowRight: 1, ArrowLeft: -1 }[e.key];
      if (by)
        setPlace((p) => ({
          at: Math.min(last, Math.max(0, p.at + by)),
          back: by < 0,
        }));
    };
    window.addEventListener("keydown", press);
    return () => window.removeEventListener("keydown", press);
  }, [last]);

  const card = cards[at];
  if (!card) return null;
  const colour = { win: "text-win", loss: "text-loss" };
  return (
    <section
      aria-label="Story"
      className="flex grow flex-col"
      onTouchStart={(e) => {
        const finger = e.touches[0];
        touch.current =
          finger && e.touches.length === 1
            ? { x: finger.clientX, y: finger.clientY }
            : null;
      }}
      onTouchEnd={(e) => {
        const finger = e.changedTouches[0];
        if (!touch.current || !finger) return;
        const x = finger.clientX - touch.current.x;
        const y = finger.clientY - touch.current.y;
        touch.current = null;
        if (Math.abs(x) > 50 && Math.abs(x) > 2 * Math.abs(y))
          move(x < 0 ? 1 : -1);
      }}
    >
      <div aria-hidden="true" className="flex gap-1">
        {cards.map((c, i) => (
          <span
            key={c.title}
            className={`h-1 grow rounded-mark ${i <= at ? "bg-ink" : "bg-line"}`}
          />
        ))}
      </div>
      <div
        aria-live="polite"
        className="flex grow flex-col justify-center overflow-x-clip py-8"
      >
        <div
          key={at}
          className={`transition-transform duration-300 ease-out ${back ? "starting:-translate-x-8" : "starting:translate-x-8"}`}
        >
          <p className="sr-only">
            Card {at + 1} of {cards.length}
          </p>
          <h2 className="text-title">{card.title}</h2>
          <p
            className={`mt-3 text-display font-extrabold tabular-nums [font-stretch:70%] ${card.result ? colour[card.result] : ""}`}
          >
            {card.figure}
          </p>
          <div className="mt-6 grid max-w-prose gap-3 text-section">
            {card.body}
          </div>
        </div>
      </div>
      <div className="sticky bottom-0 flex justify-between gap-3 bg-ground py-3">
        <Button disabled={at === 0} onClick={() => move(-1)}>
          Back
        </Button>
        {at < last ? (
          <Button key="next" look="main" onClick={() => move(1)}>
            Next
          </Button>
        ) : (
          <Button key="next" onClick={() => move(-last)}>
            Start again
          </Button>
        )}
      </div>
    </section>
  );
}
