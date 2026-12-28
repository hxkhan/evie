// Who ran when: a lane for each task of a run, with a bar wherever the task
// was running. It is drawn from the steps Evie's scheduler reported, so it
// shows what really happened in this run.

// a step is [kind, task, ms] and, for a task being started, [.., parent, name]
export type Step = [number, number, number, number?, string?];
const started = 0;
const running = 1;
const finished = 3;

const maxLanes = 12;

type Lane = { name: string; from: number; to: number; runs: [number, number][]; open: number | null };

const el = (tag: string, className: string, text = "") => {
  const e = document.createElement(tag);
  e.className = className;
  if (text) e.textContent = text;
  return e;
};

const ms = (n: number) => (n < 1 ? `${(n * 1000).toFixed(0)} µs` : n < 100 ? `${n.toFixed(1)} ms` : `${n.toFixed(0)} ms`);

// timeline draws the steps of a run, or returns null when no task was started
export function timeline(steps: Step[], cut: boolean): HTMLElement | null {
  if (!steps.some((s) => s[0] === started)) return null;
  const begin = steps[0][2];
  const end = steps[steps.length - 1][2];
  const span = Math.max(end - begin, 0.001);

  const lanes = new Map<number, Lane>();
  const lane = (task: number, at: number) => {
    let l = lanes.get(task);
    if (!l) lanes.set(task, (l = { name: task === 0 ? "main" : "task", from: at, to: end, runs: [], open: null }));
    return l;
  };
  for (const [kind, task, at, , name] of steps) {
    const l = lane(task, at);
    if (kind === started) l.name = name || "task";
    else if (kind === running) l.open = at;
    else {
      // waiting or finished: the stretch it ran for is over
      if (l.open !== null) l.runs.push([l.open, at]);
      l.open = null;
      if (kind === finished) l.to = at;
    }
  }
  for (const l of lanes.values()) if (l.open !== null) l.runs.push([l.open, end]);

  // tasks that run the same function are told apart by the order they started in
  const count = new Map<string, number>();
  for (const l of lanes.values()) count.set(l.name, (count.get(l.name) ?? 0) + 1);
  const seen = new Map<string, number>();

  const root = el("div", "timeline");
  root.append(el("div", "timeline__title", "Who ran when"));
  const pct = (at: number) => `${(((at - begin) / span) * 100).toFixed(3)}%`;
  let drawn = 0;
  for (const l of lanes.values()) {
    if (drawn++ === maxLanes) {
      root.append(el("p", "timeline__note", `and ${lanes.size - maxLanes} more tasks`));
      break;
    }
    const nth = (seen.get(l.name) ?? 0) + 1;
    seen.set(l.name, nth);
    const row = el("div", "timeline__lane");
    row.append(el("span", "timeline__name", (count.get(l.name) ?? 0) > 1 ? `${l.name} ${nth}` : l.name));
    const track = el("span", "timeline__track");
    const life = el("i", "timeline__life");
    life.style.left = pct(l.from);
    life.style.width = `${(((l.to - l.from) / span) * 100).toFixed(3)}%`;
    track.append(life);
    let ran = 0;
    for (const [from, to] of l.runs) {
      const bar = el("i", "timeline__run");
      bar.style.left = pct(from);
      bar.style.width = `${(((to - from) / span) * 100).toFixed(3)}%`;
      track.append(bar);
      ran += to - from;
    }
    row.title = `${l.name}: ran ${l.runs.length === 1 ? "once" : `${l.runs.length} times`}, ${ms(ran)} in all`;
    row.append(track);
    root.append(row);
  }
  const axis = el("div", "timeline__axis");
  axis.append(el("span", "", "0"), el("span", "", ms(span)));
  root.append(axis);
  root.append(el("p", "timeline__note", `A bar is a task running, the line under it the task waiting. Only one bar is ever drawn at a time.${cut ? " This run had more steps than are shown." : ""}`));
  return root;
}
