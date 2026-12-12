import { createHash } from "node:crypto";

const runners = new Set(["ubuntu-24.04", "macos-latest", "windows-latest"]);
const enginePrefix = "github.com/sqlrs/engine-local/";
const cliPrefix = "github.com/sqlrs/cli/";
const requiredEngine = [enginePrefix + "internal/prepare", enginePrefix + "internal/prepare/queue"];
const requiredCli = [cliPrefix + "internal/app"];
const passes = ({ covered, total }) => total > 0 && BigInt(covered) * 100n >= BigInt(total) * 95n;

/** R01 in issue174-coverage-program-2026-11-18.md: read one exact command's
 * profile. Repeated declarations of the same block share a denominator; their
 * hit presence is combined only inside the verified campaign below.
 */
function parseProfile(text, prefix) {
  const lines = text.split(/\r?\n/);
  if (!/^mode: (count|set|atomic)$/.test(lines.shift())) throw new Error("invalid coverage mode");
  const blocks = new Map();
  for (const line of lines) {
    if (line === "") continue;
    const match = /^(.+):(\d+)\.(\d+),(\d+)\.(\d+) (\d+) (\d+)$/.exec(line);
    if (!match) throw new Error("invalid coverage block");
    const [, rawFile, sl, sc, el, ec, statements, hits] = match;
    const coordinates = [sl, sc, el, ec].map(Number);
    const size = Number(statements);
    if (coordinates.some(value => !Number.isSafeInteger(value) || value < 1) ||
        +el < +sl || +el === +sl && +ec < +sc || !Number.isSafeInteger(size)) throw new Error("invalid coverage coordinates or weight");
    const file = rawFile.replaceAll("\\", "/");
    if (!file.startsWith(prefix)) throw new Error("foreign module in coverage profile");
    const location = `${sl}.${sc},${el}.${ec}`;
    const key = `${file}:${location}`;
    const previous = blocks.get(key);
    if (previous && previous.statements !== size) throw new Error("conflicting coverage block weights");
    blocks.set(key, { file, location, statements: size, covered: Boolean(previous?.covered || BigInt(hits) > 0n) });
  }
  return blocks;
}

function add(left, right) {
  const result = { covered: left.covered + right.covered, total: left.total + right.total };
  if (!Number.isSafeInteger(result.total)) throw new Error("coverage total overflow");
  return result;
}

function summarize(profiles, prefix) {
  const blocks = new Map();
  for (const profile of profiles) {
    for (const [key, block] of parseProfile(profile, prefix)) {
      const previous = blocks.get(key);
      if (previous && previous.statements !== block.statements) throw new Error("conflicting campaign block weights");
      blocks.set(key, { ...block, covered: Boolean(previous?.covered || block.covered) });
    }
  }
  let module = { covered: 0, total: 0 };
  const packages = new Map();
  const uncovered = [];
  const sorted = [...blocks.entries()].sort(([left], [right]) => left.localeCompare(right));
  for (const [, block] of sorted) {
    const value = { covered: block.covered ? block.statements : 0, total: block.statements };
    module = add(module, value);
    const name = block.file.slice(0, block.file.lastIndexOf("/"));
    packages.set(name, add(packages.get(name) ?? { covered: 0, total: 0 }, value));
    if (!block.covered && block.statements > 0) uncovered.push({ file: block.file, location: block.location, statements: block.statements });
  }
  return {
    module,
    packages: [...packages].map(([name, value]) => ({ name, ...value })).sort((a, b) => a.name.localeCompare(b.name)),
    uncovered,
    profile: "mode: set\n" + sorted.map(([key, value]) => `${key} ${value.statements} ${value.covered ? 1 : 0}`).join("\n") + "\n",
  };
}

/** Evaluate exactly one successful default campaign on one OS/revision.
 * Engine contributors follow an explicit complete same-source layout; native evidence
 * stays separate and is rejected as a replacement shard. Every raw profile is
 * bound to its successful command's manifest by SHA-256. The 95% threshold is
 * fixed: module totals and the issue's affected packages must each meet it.
 */
export function evaluateCoverageCampaign(input) {
  if (!input || !runners.has(input.runner) || !/^[0-9a-f]{40}(?:[0-9a-f]{24})?$/.test(input.sourceRevision)) throw new Error("invalid campaign identity");
  const layout = input.engineLayout ?? "fast-slow";
  let engineScopes;
  if (layout === "fast-slow") engineScopes = ["engine-fast", "engine-slow"];
  else if (layout === "windows-isolated" && input.runner === "windows-latest") engineScopes = ["engine-fast", "engine-slow", "engine-prepare", "engine-queue"];
  else throw new Error("invalid engine campaign layout");
  if (!Array.isArray(input.engine) || input.engine.length !== engineScopes.length) throw new Error("incomplete engine campaign");
  const scopes = new Set();
  function verify(item, allowed) {
    const manifest = item?.manifest;
    if (typeof item?.profile !== "string" || !manifest || manifest.sourceRevision !== input.sourceRevision || manifest.runner !== input.runner ||
        manifest.exitCode !== 0 || !allowed.includes(manifest.scope) || scopes.has(manifest.scope)) throw new Error("failed, mixed or incomplete coverage provenance");
    if (createHash("sha256").update(item.profile).digest("hex") !== manifest.profileSha256) throw new Error("coverage digest mismatch");
    scopes.add(manifest.scope);
    return item.profile;
  }
  const engine = summarize(input.engine.map(item => verify(item, engineScopes)), enginePrefix);
  const cli = summarize([verify(input.cli, ["cli-default"])], cliPrefix);
  const failures = [];
  for (const [name, value, required] of [["engine", engine, requiredEngine], ["cli", cli, requiredCli]]) {
    if (!passes(value.module)) failures.push(`${name}: module coverage missing or below 95%`);
    for (const pkg of required) {
      const found = value.packages.find(value => value.name === pkg);
      if (!found || !passes(found)) failures.push(`${pkg}: affected-package coverage missing or below 95%`);
    }
  }
  return { ok: failures.length === 0, sourceRevision: input.sourceRevision, runner: input.runner, engineLayout: layout, failures, engine, cli };
}
