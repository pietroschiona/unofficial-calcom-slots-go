// Benchmark: run the upstream getSlots over pre-built scenario inputs and
// report the in-process loop time as loop_ns. Inputs are built once, outside
// the timer, so this measures slot computation — the same work as the Go bench.
import fs from "node:fs";
import path from "node:path";
import { compute, loadScenario, prepare } from "./run";

const [target, repeatRaw] = process.argv.slice(2);
const repeat = Number(repeatRaw);
if (!target || !Number.isInteger(repeat) || repeat < 1) {
  console.error("usage: bench.ts <corpus-dir|scenario.json> <repeat>");
  process.exit(2);
}

const files = fs.statSync(target).isDirectory()
  ? fs.readdirSync(target).filter((f) => f.endsWith(".json")).sort().map((f) => path.join(target, f))
  : [target];
if (files.length === 0) {
  console.error("no corpus files");
  process.exit(2);
}

const scenarios = files.map((f) => loadScenario(f));
const prepared = await Promise.all(scenarios.map(prepare));
let perRound = 0;
for (const input of prepared) {
  perRound += (await compute(input)).length;
}

let checksum = 0;
const start = process.hrtime.bigint();
for (let round = 0; round < repeat; round++) {
  for (const input of prepared) {
    checksum += (await compute(input)).length;
  }
}
const loopNs = Number(process.hrtime.bigint() - start);

// The checksum must describe the work, not the clock.
if (checksum !== perRound * repeat) {
  console.error("checksum mismatch");
  process.exit(2);
}

process.stdout.write(
  JSON.stringify({
    impl: "ts-calcom-slots",
    requests: scenarios.length,
    repeat,
    loop_ns: loopNs,
    checksum,
  }) + "\n"
);
