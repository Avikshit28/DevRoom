// A CRT workstation drawn as a brightness field, sampled per character cell.
//
// Nothing here touches the DOM: the renderer asks for a brightness and a
// material per cell, so the same function can be printed to a terminal to
// check the drawing before it is ever put on a canvas.

export const GLYPHS = " .`:-=+*xXS8@#";

export type Material = "void" | "screen" | "bezel" | "chassis" | "key";

export type Cell = { b: number; m: Material };

/** Deterministic hash in [0,1). Stands in for a noise texture. */
function hash(n: number): number {
  const s = Math.sin(n * 127.1) * 43758.5453;
  return s - Math.floor(s);
}

/** Distance outside an axis-aligned box; 0 or less means inside. */
function box(px: number, py: number, hx: number, hy: number): number {
  return Math.max(Math.abs(px) - hx, Math.abs(py) - hy);
}

/**
 * Samples the scene.
 * @param u -1..1 across the frame, aspect corrected
 * @param v -1..1 down the frame
 * @param t seconds
 */
export function sample(u: number, v: number, t: number): Cell {
  // --- chassis geometry -----------------------------------------------
  const monitor = box(u, v + 0.18, 0.66, 0.46);
  const screen = box(u, v + 0.2, 0.56, 0.36);
  const neck = box(u, v - 0.4, 0.11, 0.1);
  const base = box(u, v - 0.52, 0.3, 0.035);
  const keyboard = box(u, v - 0.72, 0.52, 0.055);

  // --- the screen ------------------------------------------------------
  if (screen < 0) {
    // Screen space, 0..1 from the top-left of the display.
    const sx = (u + 0.56) / 1.12;
    const sy = (v + 0.2 + 0.36) / 0.72;

    const rows = 17;
    const scroll = t * 1.6;
    const line = Math.floor(sy * rows + scroll);

    // Each line of "code": an indent, a length, and gaps between words.
    const indent = hash(line) * 0.22;
    const len = 0.3 + hash(line + 31) * 0.62;
    const col = (sx - indent) / Math.max(len, 0.001);

    let b = 0.06; // the dark glass between glyphs
    if (col > 0 && col < 1) {
      const cell = Math.floor(sx * 46) + line * 17;
      if (hash(cell) > 0.28) b = 0.62 + hash(cell + 5) * 0.3;
      else b = 0.1;
    }

    // A caret on the newest line, blinking.
    const caretLine = Math.floor(rows + scroll) - 1;
    if (line === caretLine && col > 0.98 && col < 1.12 && Math.sin(t * 6) > 0) b = 1;

    // Scanline sweeping down, and the CRT's own gentle flicker.
    const sweep = (t * 0.33) % 1.6 - 0.3;
    b += 0.5 * Math.exp(-((sy - sweep) ** 2) / 0.0014);
    b *= 0.94 + 0.06 * Math.sin(t * 31);

    // Corners fall off, the way a curved tube does.
    const r = Math.hypot(u / 0.56, (v + 0.2) / 0.36);
    b *= 1 - 0.45 * Math.max(0, r - 0.72) ** 2 * 4;

    return { b: Math.max(0, Math.min(1, b)), m: "screen" };
  }

  // --- bezel around the screen ----------------------------------------
  if (monitor < 0) {
    // Brighter right at the inner and outer lips, so the shape reads.
    const lip = Math.min(-screen, -monitor);
    const b = 0.5 - Math.min(lip, 0.07) * 3.4 + hash(Math.floor(u * 90) + Math.floor(v * 90) * 7) * 0.07;
    return { b: Math.max(0.12, b), m: "bezel" };
  }

  // --- stand and base --------------------------------------------------
  const stand = Math.min(neck, base);
  if (stand < 0) {
    const b = 0.42 - Math.min(-stand, 0.05) * 3 + hash(Math.floor(u * 70) * 3 + Math.floor(v * 70)) * 0.06;
    return { b: Math.max(0.12, b), m: "chassis" };
  }

  // --- keyboard --------------------------------------------------------
  if (keyboard < 0) {
    const kx = Math.floor((u + 0.52) * 30);
    const ky = Math.floor((v - 0.72 + 0.055) * 26);
    const keyLit = hash(kx * 7 + ky * 13) > 0.55;
    return { b: keyLit ? 0.5 : 0.22, m: "key" };
  }

  // --- the glow the screen throws into the room ------------------------
  // Kept tight and sparse: the negative space should read as black, so the
  // machine is the only thing the eye has to resolve.
  const d = Math.max(0, Math.min(monitor, Math.min(stand, keyboard)));
  const glow = 0.34 * Math.exp(-d * 11);
  if (glow < 0.05) return { b: 0, m: "void" };

  // Dither the falloff into speckle rather than a solid wash.
  const speckle = hash(Math.floor(u * 80) + Math.floor(v * 80) * 11 + Math.floor(t * 2.5));
  if (speckle > glow * 2.6) return { b: 0, m: "void" };

  return { b: Math.min(0.5, glow + speckle * 0.1), m: "void" };
}

/** Maps brightness to a glyph from the ramp. */
export function glyphFor(b: number): string {
  if (b <= 0) return " ";
  const i = Math.min(GLYPHS.length - 1, Math.floor(b * GLYPHS.length));
  return GLYPHS[i];
}

/**
 * Renders one frame as rows of glyphs. Used by the canvas renderer and by the
 * terminal preview.
 */
export function frame(cols: number, rows: number, t: number): Cell[][] {
  const out: Cell[][] = [];
  // Character cells are about twice as tall as they are wide.
  const aspect = (cols / rows) * 0.5;

  for (let y = 0; y < rows; y++) {
    const line: Cell[] = [];
    const v = (y / (rows - 1)) * 2 - 1;
    for (let x = 0; x < cols; x++) {
      const u = ((x / (cols - 1)) * 2 - 1) * aspect;
      line.push(sample(u, v, t));
    }
    out.push(line);
  }
  return out;
}
