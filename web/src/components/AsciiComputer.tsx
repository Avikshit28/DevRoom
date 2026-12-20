import { useEffect, useRef } from "react";
import { frame, glyphFor, type Material } from "./asciiScene";

// Each material gets a ramp from dim to hot. Teal for the machine, amber for
// the screen: the same two-tone split the reference art uses, and it keeps the
// glowing part of the picture on the accent colour.
const RAMPS: Record<Material, string[]> = {
  screen: ["#6b4e2a", "#9c7338", "#c2914b", "#d8a86a", "#e8bd84", "#f6dcb4", "#fff6e6"],
  bezel: ["#1f2b2b", "#2d3f3f", "#3d5655", "#4e6d6b", "#628683", "#7da3a0", "#9dc0bc"],
  chassis: ["#1b2525", "#273636", "#334848", "#415a59", "#51706e", "#648683", "#7a9c99"],
  key: ["#23312f", "#354946", "#486260", "#5d7d79", "#769894", "#92b3ae", "#b0cdc8"],
  void: ["#2a2117", "#3a2d1d", "#4a3922", "#5c4628", "#6d532d", "#7d5f33", "#8c6b39"],
};

const FONT_SIZE = 12;
const LINE_HEIGHT = 12;
const CHAR_WIDTH = 7.2;
const FPS = 24;

/**
 * A CRT workstation rendered as animated ASCII. Decorative: it carries no
 * information, so it is hidden from screen readers, and it renders a single
 * still frame when the viewer has asked for reduced motion.
 */
export default function AsciiComputer() {
  const canvasRef = useRef<HTMLCanvasElement>(null);

  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;
    const ctx = canvas.getContext("2d");
    if (!ctx) return;

    const reduced = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    let raf = 0;
    let last = 0;
    let cols = 0;
    let rows = 0;

    const resize = () => {
      const dpr = Math.min(window.devicePixelRatio || 1, 2);
      const w = canvas.clientWidth;
      const h = canvas.clientHeight;
      if (w === 0 || h === 0) return;

      canvas.width = Math.round(w * dpr);
      canvas.height = Math.round(h * dpr);
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
      ctx.font = `${FONT_SIZE}px "IBM Plex Mono", ui-monospace, monospace`;
      ctx.textBaseline = "top";

      cols = Math.max(32, Math.floor(w / CHAR_WIDTH));
      rows = Math.max(20, Math.floor(h / LINE_HEIGHT));
    };

    const draw = (t: number) => {
      if (cols === 0) return;
      const cells = frame(cols, rows, t);

      ctx.clearRect(0, 0, canvas.clientWidth, canvas.clientHeight);

      for (let y = 0; y < rows; y++) {
        const row = cells[y];
        // Draw runs of one colour in a single fillText rather than calling it
        // per character: ~5000 cells a frame is far too many separate calls.
        let runStart = 0;
        let runColor = "";
        let run = "";

        const flush = () => {
          if (run.trim() !== "") {
            ctx.fillStyle = runColor;
            ctx.fillText(run, runStart * CHAR_WIDTH, y * LINE_HEIGHT);
          }
          run = "";
        };

        for (let x = 0; x < cols; x++) {
          const cell = row[x];
          const ramp = RAMPS[cell.m];
          const color =
            cell.b <= 0 ? "" : ramp[Math.min(ramp.length - 1, Math.floor(cell.b * ramp.length))];

          if (color !== runColor) {
            flush();
            runStart = x;
            runColor = color;
          }
          run += glyphFor(cell.b);
        }
        flush();
      }
    };

    const loop = (now: number) => {
      raf = requestAnimationFrame(loop);
      if (now - last < 1000 / FPS) return;
      last = now;
      draw(now / 1000);
    };

    resize();
    if (reduced) {
      draw(3.2);
    } else {
      raf = requestAnimationFrame(loop);
    }

    const observer = new ResizeObserver(() => {
      resize();
      if (reduced) draw(3.2);
    });
    observer.observe(canvas);

    return () => {
      cancelAnimationFrame(raf);
      observer.disconnect();
    };
  }, []);

  return (
    <canvas
      ref={canvasRef}
      aria-hidden="true"
      style={{ width: "100%", height: "100%", display: "block" }}
    />
  );
}
