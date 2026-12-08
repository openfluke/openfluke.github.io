/**
 * 121. TypeScript / WASM — trainSGD and .entity round-trip.
 * Run: npx tsx main.ts  (after npm install @openfluke/welvet@1.1.1)
 */
import {
  init,
  createGrid,
  assertEngineVersion,
  DType,
} from "@openfluke/welvet";

async function main(): Promise<void> {
  await init();
  assertEngineVersion();

  const g = createGrid({ depth: 1, rows: 1, cols: 1, layers_per_cell: 1 });
  const x = new Float32Array(8);
  for (let i = 0; i < 8; i++) x[i] = 0.05 * (i + 1);
  const y = new Float32Array([0, 0, 0, 1]);

  try {
    g.placeDense(
      JSON.stringify({
        in: 8,
        out: 4,
        act: "relu",
        dtype: DType.FLOAT32,
      }),
    );
    const step = g.trainSGD(x, y, 0.05);
    if (step.error) throw new Error(step.error);
    console.log("loss", step.loss);

    const blob = g.serializeEntity();
    console.log("entity_bytes", blob.length);

    const g2 = (
      globalThis as {
        DeserializeGrid?: (b: Uint8Array) => typeof g;
      }
    ).DeserializeGrid?.(blob);
    if (!g2) throw new Error("DeserializeGrid missing");
    try {
      const fwd = g2.forward(x);
      if (fwd.error) throw new Error(fwd.error);
      console.log(
        "reloaded_out",
        Array.from(fwd.output!).map((v) => +v.toFixed(4)),
      );
    } finally {
      g2.free();
    }
  } finally {
    g.free();
  }
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
