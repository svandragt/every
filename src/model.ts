export type Task = {
  Name: string;
  Days: string[];
  Mode: string;
  Interval: number;
  Advance: number;
  Snooze: string;
  Paused: boolean;
};
export type Data = {
  Tasks: Task[];
  Clock: string;
  Private: boolean;
  Topic: string;
  Version: number;
};
export function iso(d = new Date()) {
  return [
    d.getFullYear(),
    String(d.getMonth() + 1).padStart(2, "0"),
    String(d.getDate()).padStart(2, "0"),
  ].join("-");
}
export const shift = (s: string, n: number) =>
  new Date(Date.parse(s) + n * 86400000).toISOString().slice(0, 10);
export const pretty = (s: string) =>
  new Date(s + "T12:00").toLocaleDateString("en-GB", {
    day: "numeric",
    month: "short",
    year: s.slice(0, 4) === iso().slice(0, 4) ? undefined : "numeric",
  });
export function info(t: Task, today: string) {
  const last = t.Days.at(-1)!;
  const gaps = t.Days.slice(1)
    .map((d, i) => (Date.parse(d) - Date.parse(t.Days[i])) / 86400000)
    .slice(-7)
    .sort((a, b) => a - b);
  const m = gaps.length;
  const n =
    t.Mode === "fixed"
      ? t.Interval
      : Math.round(
          (gaps[Math.floor(m / 2)] + gaps[Math.floor((m - 1) / 2)]) / 2,
        );
  const learning = t.Mode === "auto" && m < 2;
  const due = n ? shift(last, n) : "";
  const days = (Date.parse(due) - Date.parse(today)) / 86400000;
  const muted = t.Paused || t.Mode === "track" || learning || t.Snooze > today;
  const group =
    muted || last === today
      ? ""
      : days < 0
        ? "Overdue"
        : days === 0
          ? "Due today"
          : days <= t.Advance
            ? "Coming up"
            : "";
  const cadence = n === 1 ? "Daily" : "Every " + n + " days";
  const text = t.Paused
    ? "Paused"
    : t.Mode === "track"
      ? "Track only"
      : t.Snooze > today
        ? "Snoozed until " + pretty(t.Snooze)
        : learning
          ? m
            ? "About " + n + "d · Learning"
            : "Learning · 1 of 3 days"
          : cadence +
            " · " +
            (days < 0
              ? -days + "d overdue"
              : days === 0
                ? "Due today"
                : days === 1
                  ? "Tomorrow"
                  : pretty(due));
  return { last, group, text, days: muted ? Infinity : days };
}
