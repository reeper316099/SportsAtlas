import { ballSpot } from "../football";
import { ballAt, banner, middle, motionFor, type Motion, type Point } from "../motion";
import type { Play } from "../schema";

// The animated stadium. It only draws; motion.ts decides what happens. Colors are fixed because
// a night game looks the same in the light and dark app themes.

const depth = 53.3; // field width in yards
const farScale = 0.62; // how much smaller the far sideline is drawn
const visible = 64; // yards across the near edge of the picture
const spotTime = 450; // ms: camera and lines move to the new spot
const ballTime = 1500; // ms: the ball moves
const holdTime = 900; // ms: the result stays up

const ease = (p: number) => (p < 0.5 ? 4 * p * p * p : 1 - (-2 * p + 2) ** 3 / 2);
const clamp = (p: number) => Math.min(1, Math.max(0, p));
const mix = (a: number, b: number, p: number) => a + (b - a) * p;
const cameraFor = (x: number) => Math.min(94, Math.max(26, x));

/** A repeatable pseudo-random number, so the crowd does not flicker between frames. */
const noise = (n: number) => Math.abs(Math.sin(n * 91.7) * 4375.85) % 1;

interface Shot {
  play: Play;
  path: { from: number; to: number }[]; // earlier gains in this drive
  motion: Motion | null;
  fromSpot: number; // where the picture was before this play
  fromCamera: number;
}

export interface Stadium {
  element: HTMLCanvasElement;
  /** Animates one play; `done` runs when it has finished. */
  show: (
    play: Play,
    path: { from: number; to: number }[],
    rate: number,
    animate: boolean,
    done?: () => void,
  ) => void;
}

/** The picture described in words, for screen readers and as the caption. */
export function describeSpot(play: Play, team: string): string {
  const motion = motionFor(play, team);
  if (!motion) return "Ball position is not available for this entry.";
  const where = ballSpot(play.yardsToGoal);
  const spot = where === "midfield" ? where : `${where.startsWith("own") ? "its" : "the"} ${where}`;
  const heading = motion.direction === 1 ? "right →" : "← left";
  return `${play.offense} has the ball at ${spot}, moving ${heading}. Blue line: start. Gold line: line to gain. White lines: earlier gains in this drive. The ball's flight is an illustration.`;
}

export function stadium(team: string, opponent: string): Stadium {
  const canvas = document.createElement("canvas");
  canvas.className = "stadium";
  canvas.setAttribute("role", "img");
  const context = canvas.getContext("2d");
  let shot: Shot | null = null;
  let camera = 60;
  let spot = 60;
  let frame = 0;
  let timer = 0;
  let elapsed = 0;
  let width = 900;
  let height = 394;

  /** Turns field yards into screen pixels, with a simple perspective. */
  const project = (x: number, y: number, z = 0) => {
    const t = y / depth;
    const k = 1 / farScale - 1;
    const scale = 1 / (1 + k * (1 - t));
    const unit = (width / visible) * scale;
    const top = height * 0.36;
    const bottom = height * 0.97;
    return {
      x: width / 2 + (x - camera) * unit,
      y: top + ((scale - farScale) / (1 - farScale)) * (bottom - top) - z * unit,
      unit,
    };
  };

  const quad = (c: CanvasRenderingContext2D, x1: number, x2: number, fill: string) => {
    const corners = [project(x1, 0), project(x2, 0), project(x2, depth), project(x1, depth)];
    c.beginPath();
    corners.forEach((p, i) => {
      if (i === 0) c.moveTo(p.x, p.y);
      else c.lineTo(p.x, p.y);
    });
    c.closePath();
    c.fillStyle = fill;
    c.fill();
  };

  const stroke = (
    c: CanvasRenderingContext2D,
    a: Point,
    b: Point,
    color: string,
    size: number,
    glow = 0,
  ) => {
    const from = project(a.x, a.y, a.z);
    const to = project(b.x, b.y, b.z);
    c.beginPath();
    c.moveTo(from.x, from.y);
    c.lineTo(to.x, to.y);
    c.strokeStyle = color;
    c.lineWidth = size;
    c.shadowColor = color;
    c.shadowBlur = glow;
    c.stroke();
    c.shadowBlur = 0;
  };

  /** Writes text lying flat on the turf. */
  const paint = (
    c: CanvasRenderingContext2D,
    text: string,
    x: number,
    y: number,
    size: number,
    turn: number,
    longest: number,
  ) => {
    const at = project(x, y);
    const right = project(x + 1, y);
    const down = project(x, y + 1);
    c.save();
    c.transform(right.x - at.x, right.y - at.y, down.x - at.x, down.y - at.y, at.x, at.y);
    c.rotate(turn);
    c.scale(0.1, 0.1);
    c.font = `800 ${String(size * 10)}px system-ui, sans-serif`;
    c.textAlign = "center";
    c.textBaseline = "middle";
    c.fillStyle = "rgba(255,255,255,0.85)";
    c.fillText(text, 0, 0, longest * 10);
    c.restore();
  };

  const backdrop = (c: CanvasRenderingContext2D) => {
    const sky = c.createLinearGradient(0, 0, 0, height * 0.4);
    sky.addColorStop(0, "#05070f");
    sky.addColorStop(1, "#1a2036");
    c.fillStyle = sky;
    c.fillRect(0, 0, width, height);
    // A crowd of dots that slides a little as the camera pans.
    const colors = ["#be0000", "#d9dde5", "#6b7280", "#3b4256"];
    for (let i = 0; i < 700; i++) {
      const x = (((noise(i) * width * 1.5 - camera * 5) % width) + width) % width;
      const y = height * (0.17 + noise(i + 0.5) * 0.17);
      c.fillStyle = colors[i % colors.length] ?? "#6b7280";
      c.globalAlpha = 0.25 + noise(i + 0.2) * 0.35;
      c.fillRect(x, y, 3, 3);
    }
    c.globalAlpha = 1;
    for (const share of [0.12, 0.88]) {
      const light = c.createRadialGradient(
        width * share,
        height * 0.06,
        0,
        width * share,
        height * 0.06,
        width * 0.22,
      );
      light.addColorStop(0, "rgba(255,250,225,0.75)");
      light.addColorStop(0.12, "rgba(255,250,225,0.22)");
      light.addColorStop(1, "rgba(255,250,225,0)");
      c.fillStyle = light;
      c.fillRect(0, 0, width, height);
    }
    c.fillStyle = "#0f2a18";
    c.fillRect(0, height * 0.34, width, height * 0.66);
  };

  const turf = (c: CanvasRenderingContext2D) => {
    for (let i = 0; i < 20; i++) {
      quad(c, 10 + i * 5, 15 + i * 5, i % 2 === 0 ? "#1f7a3d" : "#1b6b36");
    }
    quad(c, 0, 10, "#8f0000");
    quad(c, 110, 120, "#26314f");
    const white = "rgba(255,255,255,0.75)";
    for (let x = 10; x <= 110; x += 5) {
      stroke(c, { x, y: 0, z: 0 }, { x, y: depth, z: 0 }, white, x % 10 === 0 ? 2 : 1);
    }
    for (let x = 11; x < 110; x++) {
      for (const y of [20, 33.3]) stroke(c, { x, y, z: 0 }, { x, y: y + 0.8, z: 0 }, white, 1);
    }
    for (const y of [0, depth]) stroke(c, { x: 0, y, z: 0 }, { x: 120, y, z: 0 }, "#fff", 3);
    for (let yard = 10; yard <= 90; yard += 10) {
      for (const y of [8, 45]) {
        paint(c, String(Math.min(yard, 100 - yard)), yard + 10, y, 4.2, 0, 8);
      }
    }
    // Our team is always drawn moving right, so its own end zone is on the left.
    paint(c, team.toUpperCase(), 5, middle, 5, -Math.PI / 2, 46);
    paint(c, opponent.toUpperCase(), 115, middle, 5, Math.PI / 2, 46);
  };

  const goalposts = (c: CanvasRenderingContext2D, x: number) => {
    const gold = "#f5c542";
    const [far, near] = [middle - 3.1, middle + 3.1];
    stroke(c, { x, y: middle, z: 0 }, { x, y: middle, z: 3.3 }, gold, 5);
    stroke(c, { x, y: far, z: 3.3 }, { x, y: near, z: 3.3 }, gold, 4);
    for (const y of [far, near]) stroke(c, { x, y, z: 3.3 }, { x, y, z: 10 }, gold, 4, 6);
  };

  const ball = (c: CanvasRenderingContext2D, motion: Motion, part: number) => {
    const here = ballAt(motion, part);
    const ground = project(here.x, here.y);
    c.beginPath();
    const shrink = 1 / (1 + here.z * 0.08);
    c.ellipse(
      ground.x,
      ground.y,
      ground.unit * 0.9 * shrink,
      ground.unit * 0.3 * shrink,
      0,
      0,
      Math.PI * 2,
    );
    c.fillStyle = `rgba(0,0,0,${String(0.45 * shrink)})`;
    c.fill();
    // A glowing trail behind a moving ball.
    if (motion.kind !== "still" && part > 0) {
      const steps = 28;
      const start = motion.kind === "carry" ? 0 : Math.max(0, part - 0.45);
      c.lineCap = "round";
      for (let i = 0; i < steps; i++) {
        const a = ballAt(motion, mix(start, part, i / steps));
        const b = ballAt(motion, mix(start, part, (i + 1) / steps));
        const strength = (i + 1) / steps;
        stroke(c, a, b, `rgba(255,214,102,${String(strength * 0.25)})`, 4 + strength * 12);
        stroke(c, a, b, `rgba(255,224,140,${String(strength * 0.9)})`, 1 + strength * 4);
      }
    }
    const at = project(here.x, here.y, here.z);
    const before = ballAt(motion, part - 0.02);
    const was = project(before.x, before.y, before.z);
    const moving = part > 0 && part < 1 && motion.kind !== "carry" && motion.kind !== "still";
    const angle = moving ? Math.atan2(at.y - was.y, at.x - was.x) : -0.35;
    const size = at.unit * 0.95;
    c.save();
    c.translate(at.x, at.y);
    c.rotate(angle);
    const leather = c.createRadialGradient(-size * 0.3, -size * 0.3, 1, 0, 0, size);
    leather.addColorStop(0, "#d98a4a");
    leather.addColorStop(1, "#5a2a0c");
    c.beginPath();
    c.ellipse(0, 0, size, size * 0.62, 0, 0, Math.PI * 2);
    c.fillStyle = leather;
    c.shadowColor = "rgba(255,214,102,0.9)";
    c.shadowBlur = 14;
    c.fill();
    c.shadowBlur = 0;
    // Laces spin around the ball while it is in the air.
    const spin = moving ? Math.sin(part * Math.PI * 14) * size * 0.35 : 0;
    c.strokeStyle = "#fff";
    c.lineWidth = Math.max(1, size * 0.09);
    c.beginPath();
    c.moveTo(-size * 0.45, spin);
    c.lineTo(size * 0.45, spin);
    for (const x of [-0.25, 0, 0.25]) {
      c.moveTo(size * x, spin - size * 0.17);
      c.lineTo(size * x, spin + size * 0.17);
    }
    c.stroke();
    c.restore();
  };

  const confetti = (c: CanvasRenderingContext2D, since: number) => {
    const colors = ["#be0000", "#ffffff", "#f5c542"];
    for (let i = 0; i < 160; i++) {
      const fall = since * (0.12 + noise(i + 0.7) * 0.2);
      const y = -noise(i) * height * 0.5 + fall;
      const x = noise(i + 0.3) * width + Math.sin(since / 200 + i) * 12;
      c.save();
      c.translate(x, y);
      c.rotate(since / 150 + i);
      c.fillStyle = colors[i % colors.length] ?? "#fff";
      c.fillRect(-4, -2, 8, 4);
      c.restore();
    }
  };

  const headline = (c: CanvasRenderingContext2D, play: Play, since: number) => {
    const { text, tone } = banner(play);
    const fills = { score: "#be0000", bad: "#7a1020", good: "#116b45", plain: "#2b2f38" };
    const grow = clamp(since / 350);
    // Overshoot a little, then settle.
    const scale = 1 + 2.7 * (grow - 1) ** 3 + 1.7 * (grow - 1) ** 2;
    const size = tone === "score" ? 40 : 28;
    c.save();
    c.translate(width / 2, height * 0.14);
    c.scale(Math.max(0.01, scale), Math.max(0.01, scale));
    c.font = `900 italic ${String(size)}px system-ui, sans-serif`;
    c.textAlign = "center";
    c.textBaseline = "middle";
    const half = c.measureText(text).width / 2 + 28;
    c.beginPath();
    c.roundRect(-half, -size * 0.85, half * 2, size * 1.7, 10);
    c.fillStyle = fills[tone];
    c.shadowColor = "rgba(0,0,0,0.6)";
    c.shadowBlur = 18;
    c.fill();
    c.shadowBlur = 0;
    c.strokeStyle = tone === "score" ? "#f5c542" : "rgba(255,255,255,0.5)";
    c.lineWidth = 2;
    c.stroke();
    c.fillStyle = "#fff";
    c.fillText(text, 0, 1);
    c.restore();
  };

  const draw = () => {
    if (!context || !shot) return;
    const { motion, play } = shot;
    const arrive = ease(clamp(elapsed / spotTime));
    const part = ease(clamp((elapsed - spotTime) / ballTime));
    const line = motion ? mix(shot.fromSpot, motion.from, arrive) : shot.fromSpot;
    // The camera first goes to the spot, then follows the ball.
    const follow = motion
      ? motion.kind === "launch"
        ? motion.from
        : ballAt(motion, part).x
      : shot.fromSpot;
    camera =
      elapsed < spotTime
        ? mix(shot.fromCamera, cameraFor(motion?.from ?? shot.fromSpot), arrive)
        : cameraFor(follow);
    spot = line;

    context.setTransform(canvas.width / width, 0, 0, canvas.height / height, 0, 0);
    backdrop(context);
    turf(context);
    goalposts(context, 0);
    goalposts(context, 120);
    // Earlier gains of this drive, side by side so they do not hide each other.
    shot.path.forEach((leg, i) => {
      const y = 10 + (i % 9) * 1.6;
      const from = { x: leg.from + 10, y, z: 0 };
      const to = { x: leg.to + 10, y, z: 0 };
      stroke(context, from, to, "rgba(255,255,255,0.55)", 3);
      stroke(context, to, { ...to, y: y + 0.9 }, "#fff", 3);
    });
    if (!motion) return;
    stroke(context, { x: line, y: 0, z: 0 }, { x: line, y: depth, z: 0 }, "#4da3ff", 4, 12);
    if (motion.toGain !== null) {
      const gain = motion.toGain + (line - motion.from);
      stroke(context, { x: gain, y: 0, z: 0 }, { x: gain, y: depth, z: 0 }, "#f5c542", 4, 12);
    }
    const since = elapsed - spotTime - ballTime;
    if (elapsed < spotTime) ball(context, { ...motion, kind: "still", from: line }, 0);
    else if (!(motion.kind === "launch" && since > 0)) ball(context, motion, part);
    if (since > -150) {
      if (banner(play).tone === "score") confetti(context, since + 150);
      headline(context, play, since + 150);
    }
  };

  const end = spotTime + ballTime + holdTime;
  const finish = () => {
    window.cancelAnimationFrame(frame);
    window.clearTimeout(timer);
    elapsed = end;
    draw();
  };

  new ResizeObserver(() => {
    if (!canvas.clientWidth) return;
    width = canvas.clientWidth;
    height = canvas.clientHeight;
    const ratio = window.devicePixelRatio || 1;
    canvas.width = Math.round(width * ratio);
    canvas.height = Math.round(height * ratio);
    draw();
  }).observe(canvas);

  return {
    element: canvas,
    show(play, path, rate, animate, done) {
      window.cancelAnimationFrame(frame);
      window.clearTimeout(timer);
      const motion = motionFor(play, team);
      shot = {
        play,
        path,
        motion,
        fromSpot: motion && !shot ? motion.from : spot,
        fromCamera: camera,
      };
      if (motion && !canvas.dataset["started"]) shot.fromCamera = cameraFor(motion.from);
      canvas.dataset["started"] = "true";
      canvas.setAttribute("aria-label", `${describeSpot(play, team)} ${banner(play).text}`);
      const still =
        !animate ||
        document.hidden ||
        window.matchMedia("(prefers-reduced-motion: reduce)").matches;
      if (still) {
        finish();
        if (done) timer = window.setTimeout(done, (spotTime + ballTime + holdTime) / rate);
        return;
      }
      let last: number | null = null;
      elapsed = 0;
      const tick = (now: number) => {
        elapsed = Math.min(end, elapsed + (last === null ? 0 : (now - last) * rate));
        last = now;
        draw();
        if (elapsed < end) frame = window.requestAnimationFrame(tick);
        else done?.();
      };
      draw();
      frame = window.requestAnimationFrame(tick);
    },
  };
}
