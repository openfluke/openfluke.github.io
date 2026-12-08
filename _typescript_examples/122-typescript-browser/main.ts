/**
 * 122. TypeScript / WASM — browser-style init (Node-runnable stand-in).
 * In a real page, copy dist/main.wasm to /assets and call initBrowser(url).
 * Run locally: npx tsx main.ts
 */
import {
  init,
  initBrowser,
  createGrid,
  assertEngineVersion,
  DType,
} from "@openfluke/welvet";

async function main(): Promise<void> {
  // Browser apps: await initBrowser("/assets/main.wasm");
  // Node / Bun smoke uses init() which resolves the packaged WASM path.
  if (typeof document !== "undefined") {
    await initBrowser("/assets/main.wasm");
  } else {
    await init();
  }
  assertEngineVersion();
  console.log("entry", typeof document !== "undefined" ? "initBrowser" : "init");

  const g = createGrid({ depth: 1, rows: 1, cols: 1, layers_per_cell: 1 });
  try {
    g.placeDense(
      JSON.stringify({ in: 8, out: 4, act: "relu", dtype: DType.FLOAT32 }),
    );
    const x = new Float32Array(8).fill(0.1);
    const fwd = g.forward(x);
    if (fwd.error) throw new Error(fwd.error);
    console.log("output_len", fwd.output?.length);
  } finally {
    g.free();
  }
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
