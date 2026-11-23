// CLI oracle: one scenario file → one line of JSON on stdout.
import { loadScenario, render } from "./run";

const path = process.argv[2];
if (!path) {
  console.error("usage: oracle.ts <scenario.json>");
  process.exit(2);
}
process.stdout.write((await render(loadScenario(path))) + "\n");
