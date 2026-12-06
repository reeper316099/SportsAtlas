import { describe, expect, it } from "vitest";
import { ballAt, banner, motionFor } from "./motion";
import type { Play } from "./schema";

const play: Play = {
  id: "1",
  driveId: "d",
  driveNumber: 1,
  period: 1,
  clockSeconds: 600,
  offense: "Us",
  homeScore: 0,
  awayScore: 0,
  down: 2,
  distance: 7,
  yardsToGoal: 60,
  yardsGained: 12,
  scoring: false,
  type: "Pass Reception",
  category: "pass",
  turnover: false,
  touchdown: false,
  text: null,
  explanation: [],
  explosive: false,
  winChance: null,
  players: [],
};

describe("motionFor", () => {
  it("starts and ends a pass where the data says", () => {
    const motion = motionFor(play, "Us");
    expect(motion).toMatchObject({ kind: "pass", from: 50, to: 62 });
    if (!motion) return;
    expect(ballAt(motion, 0).x).toBe(50);
    expect(ballAt(motion, 1).x).toBe(62);
    expect(ballAt(motion, 0.5).z).toBeGreaterThan(ballAt(motion, 0).z);
  });
  it("moves nothing when the landing spot is unknown", () => {
    expect(motionFor({ ...play, turnover: true }, "Us")?.kind).toBe("still");
    expect(motionFor({ ...play, yardsGained: null }, "Us")?.kind).toBe("still");
    expect(motionFor({ ...play, yardsGained: 0, type: "Pass Incompletion" }, "Us")?.to).toBe(50);
    expect(motionFor({ ...play, yardsToGoal: null }, "Us")).toBeNull();
  });
  it("kicks toward the right goalpost", () => {
    const kick = { ...play, type: "Field Goal Good", category: "special" };
    expect(motionFor(kick, "Us")?.to).toBe(120);
    expect(motionFor(kick, "Them")?.to).toBe(0);
  });
  it("carries a sack backwards", () => {
    const sack = { ...play, type: "Sack", yardsGained: -8 };
    expect(motionFor(sack, "Us")).toMatchObject({ kind: "carry", to: 42 });
  });
});

describe("banner", () => {
  it("says only what the play records", () => {
    expect(banner(play).text).toBe("FIRST DOWN  +12");
    expect(banner({ ...play, yardsGained: 3 }).text).toBe("+3 YDS");
    expect(banner({ ...play, yardsGained: -2 }).text).toBe("LOSS OF 2");
    expect(banner({ ...play, touchdown: true }).text).toBe("TOUCHDOWN");
    expect(banner({ ...play, turnover: true, type: "Interception" }).text).toBe("INTERCEPTED");
    expect(banner({ ...play, category: "admin", type: "Timeout" }).text).toBe("TIMEOUT");
  });
});
