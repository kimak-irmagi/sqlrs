import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import test from "node:test";
import { evaluateCoverageCampaign } from "./coverage-campaign.mjs";

// R01: qualification is per OS and source revision; only successful default
// engine shards in that same campaign may contribute to its statement totals.
const engine = "github.com/sqlrs/engine-local/";
const cli = "github.com/sqlrs/cli/";
const block = (file, size, hits, line = 1) => `${file}:${line}.1,${line}.20 ${size} ${hits}`;
const profile = (...rows) => `mode: count\n${rows.join("\n")}\n`;
const hash = text => createHash("sha256").update(text).digest("hex");
function artifact(scope, text) {
  return { profile: text, manifest: { sourceRevision: "a".repeat(40), runner: "windows-latest", scope, exitCode: 0, profileSha256: hash(text) } };
}
function campaign() {
  const prepare = engine + "internal/prepare/worker.go";
  const queue = engine + "internal/prepare/queue/journal.go";
  const app = cli + "internal/app/app.go";
  return { sourceRevision: "a".repeat(40), runner: "windows-latest", engine: [
    artifact("engine-fast", profile(block(prepare, 95, 1), block(prepare, 5, 0, 2), block(queue, 95, 0), block(queue, 5, 0, 2))),
    artifact("engine-slow", profile(block(prepare, 95, 0), block(prepare, 5, 0, 2), block(queue, 95, 1), block(queue, 5, 0, 2))),
  ], cli: artifact("cli-default", profile(block(app, 95, 1), block(app, 5, 0, 2))) };
}
function replaceProfile(item, body) { item.profile = body; item.manifest.profileSha256 = hash(body); }

test("same-source, same-OS default shards qualify exactly 95% with separate package totals", () => {
  const report = evaluateCoverageCampaign(campaign());
  assert.equal(report.ok, true);
  assert.equal(report.runner, "windows-latest");
  assert.deepEqual(report.engine.module, { covered: 190, total: 200 });
  assert.deepEqual(report.cli.module, { covered: 95, total: 100 });
  assert.equal(report.engine.packages.length, 2);
  assert.equal(report.engine.uncovered.length, 2);
  assert.equal(report.engine.profile.startsWith("mode: set\n"), true);
});

test("duplicate declarations inside one command do not inflate the denominator", () => {
  const input = campaign();
  replaceProfile(input.engine[0], input.engine[0].profile + input.engine[0].profile.split("\n")[1] + "\n");
  const report = evaluateCoverageCampaign(input);
  assert.deepEqual(report.engine.module, { covered: 190, total: 200 });
});

test("95% is checked without rounded display values", () => {
  const input = campaign();
  replaceProfile(input.cli, profile(block(cli + "internal/app/app.go", 9496, 1), block(cli + "internal/app/app.go", 504, 0, 2)));
  const report = evaluateCoverageCampaign(input);
  assert.equal((100 * report.cli.module.covered / report.cli.module.total).toFixed(1), "95.0");
  assert.equal(report.ok, false);
});

for (const kind of ["runner", "revision", "failed-command", "digest", "native-scope", "missing-shard", "duplicate-shard", "extra-shard"]) {
  test(`reject ${kind} instead of certifying a mixed/incomplete campaign`, () => {
    const input = campaign();
    if (kind === "runner") input.engine[1].manifest.runner = "ubuntu-24.04";
    if (kind === "revision") input.engine[1].manifest.sourceRevision = "b".repeat(40);
    if (kind === "failed-command") input.cli.manifest.exitCode = 1;
    if (kind === "digest") input.cli.profile += "\n";
    if (kind === "native-scope") input.engine[1].manifest.scope = "native-managed";
    if (kind === "missing-shard") input.engine.pop();
    if (kind === "duplicate-shard") input.engine[1] = structuredClone(input.engine[0]);
    if (kind === "extra-shard") input.engine.push(structuredClone(input.engine[0]));
    assert.throws(() => evaluateCoverageCampaign(input));
  });
}

for (const body of ["", "mode: invalid\n", "mode: count\ngarbage\n", "mode: count\nx:0.1,2.1 1 0\n", "mode: count\nx:2.9,2.1 1 0\n", "mode: count\nx:1.1,2.1 9007199254740992 0\n", "mode: count\nx:1.1,2.1 1 0\nx:1.1,2.1 2 1\n"]) {
  test(`reject malformed profile ${JSON.stringify(body)}`, () => {
    const input = campaign(); replaceProfile(input.cli, body);
    assert.throws(() => evaluateCoverageCampaign(input));
  });
}

test("reject conflicting shard weights and foreign module contamination", () => {
  const input = campaign();
  replaceProfile(input.engine[1], input.engine[1].profile.replace("95 0", "94 0"));
  assert.throws(() => evaluateCoverageCampaign(input));
  const foreign = campaign();
  replaceProfile(foreign.cli, profile(block(engine + "internal/prepare/worker.go", 100, 1)));
  assert.throws(() => evaluateCoverageCampaign(foreign));
});

test("empty or missing required packages cannot qualify through another package", () => {
  const empty = campaign(); replaceProfile(empty.cli, "mode: count\n");
  assert.equal(evaluateCoverageCampaign(empty).ok, false);
  const missing = campaign(); replaceProfile(missing.cli, profile(block(cli + "cmd/sqlrs/main.go", 100, 1)));
  assert.equal(evaluateCoverageCampaign(missing).ok, false);
});

test("an affected package below 95% cannot be hidden by unrelated coverage", () => {
  const input = campaign();
  replaceProfile(input.cli, profile(block(cli + "internal/app/app.go", 94, 1), block(cli + "internal/app/app.go", 6, 0, 2), block(cli + "cmd/sqlrs/main.go", 10000, 1)));
  const report = evaluateCoverageCampaign(input);
  assert.equal(report.ok, false);
  assert.ok(report.failures.some(value => value.includes("internal/app")));
});

test("malformed campaign identity and missing manifest are rejected", () => {
  for (const mutate of [input => { input.runner = "foreign"; }, input => { input.sourceRevision = "not-a-revision"; }, input => { delete input.cli.manifest; }]) {
    const input = campaign(); mutate(input); assert.throws(() => evaluateCoverageCampaign(input));
  }
});

// R01 integration: the delivered Windows job layout contributes four physical
// commands to one default campaign. The legacy two-shard cases above remain.
function isolatedCampaign() {
  const input = campaign();
  input.engineLayout = "windows-isolated";
  input.engine.push(artifact("engine-prepare", input.engine[0].profile));
  input.engine.push(artifact("engine-queue", input.engine[1].profile));
  return input;
}

test("explicit Windows isolated layout requires all four successful contributors", () => {
  const report = evaluateCoverageCampaign(isolatedCampaign());
  assert.equal(report.ok, true);
  assert.equal(report.engineLayout, "windows-isolated");
  assert.deepEqual(report.engine.module, { covered: 190, total: 200 });
});

for (const kind of ["missing", "extra", "duplicate", "native", "runner", "revision", "failed", "digest", "non-windows", "unknown-layout"]) {
  test(`isolated layout rejects ${kind} contributor provenance`, () => {
    const input = isolatedCampaign();
    if (kind === "missing") input.engine.pop();
    if (kind === "extra") input.engine.push(structuredClone(input.engine[0]));
    if (kind === "duplicate") input.engine[3] = structuredClone(input.engine[2]);
    if (kind === "native") input.engine[3].manifest.scope = "native-managed";
    if (kind === "runner") input.engine[3].manifest.runner = "ubuntu-24.04";
    if (kind === "revision") input.engine[3].manifest.sourceRevision = "b".repeat(40);
    if (kind === "failed") input.engine[3].manifest.exitCode = 1;
    if (kind === "digest") input.engine[3].profile += "\n";
    if (kind === "non-windows") input.runner = "ubuntu-24.04";
    if (kind === "unknown-layout") input.engineLayout = "unknown";
    assert.throws(() => evaluateCoverageCampaign(input));
  });
}
