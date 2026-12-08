/**
 * 120. TypeScript / WASM — npm install and Dense forward.
 * Run: npm install @openfluke/welvet@1.1.1 && npx tsx main.ts
 */
import {
  init,
  createGrid,
  assertEngineVersion,
  WELVET_ENGINE_VERSION,
  DType,
} from "@openfluke/welvet";

async function main(): Promise<void> {
  await init();
  assertEngineVersion();
  console.log("npm_package", WELVET_ENGINE_VERSION);
  console.log("binding", "wasm");

  const g = createGrid({ depth: 1, rows: 1, cols: 1, layers_per_cell: 1 });
  try {
    g.placeDense(
      JSON.stringify({
        in: 8,
        out: 4,
        act: "relu",
        dtype: DType.FLOAT32,
      }),
    );
    const x = new Float32Array(8);
    for (let i = 0; i < 8; i++) x[i] = 0.05 * (i + 1);
    const fwd = g.forward(x);
    if (fwd.error) throw new Error(fwd.error);
    console.log(
      "input",
      Array.from(x).map((v) => +v.toFixed(4)),
    );
    console.log(
      "output",
      Array.from(fwd.output!).map((v) => +v.toFixed(4)),
    );
  } finally {
    g.free();
  }
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
