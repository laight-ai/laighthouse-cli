#!/usr/bin/env node
// npm이 OS에 맞춰 받아 둔 플랫폼 패키지(optionalDependencies)에서 Go 바이너리를 찾아 실행한다.
"use strict";

const { spawn } = require("child_process");
const os = require("os");

const NAME = "laighthouse-cli";
const pkg = `@laight-ai/${NAME}-${process.platform}-${process.arch}`;
const exe = process.platform === "win32" ? `${NAME}.exe` : NAME;

let bin;
try {
  bin = require.resolve(`${pkg}/bin/${exe}`);
} catch {
  console.error(
    `${NAME}: ${process.platform}-${process.arch}용 바이너리(${pkg})가 설치되지 않았습니다.\n` +
      "지원하지 않는 OS이거나, --omit=optional·--no-optional로 설치했을 수 있습니다. 옵션 없이 다시 설치해 주세요.",
  );
  process.exit(1);
}

const child = spawn(bin, process.argv.slice(2), { stdio: "inherit" });

if (process.platform !== "win32") {
  // Ctrl+C·Ctrl+\·터미널 끊김은 프로세스 그룹 전체로 가서 바이너리도 직접 받으므로, 넘기지 않고 바이너리가 끝나기를 기다린다.
  for (const sig of ["SIGINT", "SIGQUIT", "SIGHUP"]) process.on(sig, () => {});
  // SIGTERM은 보통 래퍼 PID에만 오므로(timeout·프로세스 관리자) 넘겨서 바이너리가 고아로 남지 않게 한다.
  process.on("SIGTERM", () => child.kill("SIGTERM"));
}

child.on("error", (err) => {
  console.error(`${NAME}: 실행하지 못했습니다: ${err.message}`);
  process.exit(1);
});
child.on("exit", (code, signal) => {
  if (signal) {
    // 같은 신호로 끝나야 셸이 알아챈다(반복문에서 Ctrl+C를 누르면 반복문도 멈춘다).
    process.removeAllListeners(signal);
    process.kill(process.pid, signal);
    // Node가 무시하는 신호(SIGPIPE 등)라 여기까지 오면 셸 관례대로 128+번호로 끝낸다.
    process.exit(128 + (os.constants.signals[signal] ?? 0));
  }
  process.exit(code ?? 1);
});
