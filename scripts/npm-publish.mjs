#!/usr/bin/env node
// goreleaser가 만든 dist/ 바이너리로 npm 패키지를 만들어 게시한다.
// 플랫폼마다 바이너리 하나만 담은 패키지(@laight-ai/<이름>-<os>-<cpu>)를 먼저 올리고,
// 그 패키지들을 optionalDependencies로 묶은 메인 패키지(npm/)를 마지막에 올린다.
//
//   node scripts/npm-publish.mjs <버전> [--dry-run]
//
// 이미 올라간 버전은 건너뛰므로 실패한 릴리스를 다시 돌려도 된다.
import { execFileSync } from "node:child_process";
import { chmodSync, copyFileSync, cpSync, mkdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { join } from "node:path";

const [version, ...flags] = process.argv.slice(2);
if (!version || !/^\d+\.\d+\.\d+/.test(version)) {
  console.error("사용법: node scripts/npm-publish.mjs <버전> [--dry-run]");
  process.exit(1);
}
const dryRun = flags.includes("--dry-run");

const GOOS = { darwin: "darwin", linux: "linux", windows: "win32" };
const GOARCH = { amd64: "x64", arm64: "arm64" };

const main = JSON.parse(readFileSync("npm/package.json", "utf8"));
const binName = Object.keys(main.bin)[0];
const out = "dist/npm";
rmSync(out, { recursive: true, force: true });

const artifacts = JSON.parse(readFileSync("dist/artifacts.json", "utf8")).filter((a) => a.type === "Binary");
if (artifacts.length === 0) throw new Error("dist/artifacts.json에 바이너리가 없습니다. goreleaser를 먼저 실행하세요.");

const platformPkgs = [];
for (const a of artifacts) {
  const os = GOOS[a.goos];
  const cpu = GOARCH[a.goarch];
  if (!os || !cpu) throw new Error(`npm에 대응하는 플랫폼이 없습니다: ${a.goos}/${a.goarch}`);

  const name = `${main.name}-${os}-${cpu}`;
  const dir = join(out, `${os}-${cpu}`);
  const exe = os === "win32" ? `${binName}.exe` : binName;
  mkdirSync(join(dir, "bin"), { recursive: true });
  copyFileSync(a.path, join(dir, "bin", exe));
  chmodSync(join(dir, "bin", exe), 0o755);
  writeJSON(join(dir, "package.json"), {
    name,
    version,
    description: `${main.name}의 ${os}-${cpu} 바이너리`,
    license: main.license,
    repository: main.repository,
    os: [os],
    cpu: [cpu],
    files: ["bin/"],
    publishConfig: main.publishConfig,
  });
  platformPkgs.push({ name, dir });
}

const mainDir = join(out, "main");
cpSync("npm", mainDir, { recursive: true });
copyFileSync("README.md", join(mainDir, "README.md"));
writeJSON(join(mainDir, "package.json"), {
  ...main,
  version,
  optionalDependencies: Object.fromEntries(platformPkgs.map((p) => [p.name, version])),
});

for (const p of [...platformPkgs, { name: main.name, dir: mainDir }]) publish(p);

function publish({ name, dir }) {
  if (published(name)) {
    console.log(`건너뜀: ${name}@${version}은 이미 올라가 있습니다.`);
    return;
  }
  const args = ["publish", dir];
  if (version.includes("-")) args.push("--tag", "next");
  if (dryRun) args.push("--dry-run");
  execFileSync("npm", args, { stdio: "inherit" });
}

function published(name) {
  try {
    execFileSync("npm", ["view", `${name}@${version}`, "version"], { stdio: ["ignore", "pipe", "ignore"] });
    return true;
  } catch {
    return false;
  }
}

function writeJSON(path, value) {
  writeFileSync(path, JSON.stringify(value, null, 2) + "\n");
}
