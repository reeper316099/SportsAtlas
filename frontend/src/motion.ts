import { fieldMarks } from "./football";
import type { Play } from "./schema";

// What the replay animates, worked out without drawing anything. Distances are in yards,
// measured from the left end line (so the left goal line is at 10 and the right at 110).
// Only the start and yards gained come from the data; the flight shapes are illustrations.

export interface Point {
  x: number;
  y: number; // across the field, 0 (far sideline) to 53.3
  z: number; // height
}

export type MotionKind = "carry" | "pass" | "kickGood" | "kickShort" | "launch" | "still";

export interface Motion {
  kind: MotionKind;
  from: number;
  to: number;
  direction: 1 | -1;
  toGain: number | null;
}

export const middle = 26.65;
const endLine = (direction: 1 | -1) => (direction === 1 ? 120 : 0);

/** Chooses an animation. null means the ball's position is not available. */
export function motionFor(play: Play, team: string): Motion | null {
  const marks = fieldMarks(play, team);
  if (!marks) return null;
  const from = marks.start + 10;
  const base = {
    from,
    to: from,
    direction: marks.direction,
    toGain: marks.toGain === null ? null : marks.toGain + 10,
  };
  if (play.type === "Field Goal Good") {
    return { ...base, kind: "kickGood", to: endLine(marks.direction) };
  }
  // We do not know how a kick missed, so it simply fades out on the way.
  if (play.type === "Field Goal Missed") {
    return { ...base, kind: "kickShort", to: from + (endLine(marks.direction) - from) * 0.7 };
  }
  // Where a punt or kickoff lands is not in the data: the ball goes up and leaves the picture.
  if (play.type === "Punt" || play.type === "Kickoff") {
    return { ...base, kind: "launch", to: from + marks.direction * 12 };
  }
  if (marks.end === null) return { ...base, kind: "still" };
  const thrown = play.category === "pass" && play.type !== "Sack" && play.yardsGained !== 0;
  return { ...base, kind: thrown ? "pass" : "carry", to: marks.end + 10 };
}

/** Where the ball is when the animation is `part` (0 to 1) of the way through. */
export function ballAt(motion: Motion, part: number): Point {
  const p = Math.min(1, Math.max(0, part));
  const along = motion.from + (motion.to - motion.from) * p;
  const arc = 4 * p * (1 - p);
  switch (motion.kind) {
    case "carry":
      return { x: along, y: middle, z: 1 + Math.abs(Math.sin(p * Math.PI * 7)) * 0.5 };
    case "pass": {
      const height = Math.min(9, 3 + Math.abs(motion.to - motion.from) * 0.22);
      return { x: along, y: middle, z: 1 + height * arc };
    }
    case "kickGood":
      // Ends above the 3.3-yard crossbar.
      return { x: along, y: middle, z: 7 * p + 8 * arc };
    case "kickShort":
      return { x: along, y: middle, z: 10 * arc };
    case "launch":
      return { x: along, y: middle, z: 28 * p * (2 - p) };
    case "still":
      return { x: motion.from, y: middle, z: 0.8 };
  }
}

export interface Banner {
  text: string;
  tone: "score" | "bad" | "good" | "plain";
}

/** The big words shown when a play ends, built only from the play's own fields. */
export function banner(play: Play): Banner {
  const bad = (text: string): Banner => ({ text, tone: "bad" });
  const plain = (text: string): Banner => ({ text, tone: "plain" });
  if (play.turnover) {
    if (play.type.includes("Interception")) return bad("INTERCEPTED");
    return bad(play.type.includes("Fumble") ? "FUMBLE LOST" : "TURNOVER");
  }
  if (play.type === "Field Goal Good") return { text: "FIELD GOAL IS GOOD", tone: "score" };
  if (play.type === "Field Goal Missed") return bad("NO GOOD");
  if (play.touchdown) return { text: "TOUCHDOWN", tone: "score" };
  if (play.type === "Pass Incompletion") return plain("INCOMPLETE");
  if (play.type === "Sack") return bad("SACK");
  if (play.category === "penalty" || play.type === "Penalty") return bad("PENALTY");
  const yards = play.yardsGained;
  if ((play.category === "run" || play.category === "pass") && yards !== null) {
    const goalToGo = play.yardsToGoal !== null && (play.distance ?? 0) >= play.yardsToGoal;
    if (play.down !== null && play.distance !== null && play.distance > 0 && !goalToGo) {
      if (yards >= play.distance) return { text: `FIRST DOWN  +${String(yards)}`, tone: "good" };
    }
    if (yards === 0) return plain("NO GAIN");
    return yards > 0
      ? { text: `+${String(yards)} YDS`, tone: "good" }
      : bad(`LOSS OF ${String(-yards)}`);
  }
  return plain(play.type.toUpperCase());
}
