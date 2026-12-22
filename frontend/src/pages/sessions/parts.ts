import type { Session } from "../../api/analytics";

export const sessionTitle = (s: Session) =>
  new Date(s.start).toLocaleDateString(undefined, {
    weekday: "long",
    year: "numeric",
    month: "long",
    day: "numeric",
  });

/** When its first and last game ended, which is when their screenshots were taken. */
export const times = (s: Session) => {
  const time = (at: string) =>
    new Date(at).toLocaleTimeString(undefined, { timeStyle: "short" });
  return s.games === 1 ? time(s.start) : `${time(s.start)} to ${time(s.end)}`;
};
