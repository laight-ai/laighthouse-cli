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

// 실행기 PID에만 온 종료 신호도 바이너리에 닿도록 넘긴다. Ctrl+C처럼 프로세스 그룹 전체로 가면
// 바이너리가 같은 신호를 두 번 받지만, 바이너리에는 신호 처리기가 없어 첫 신호에 끝나므로 문제가 없다.
const FORWARD = ["SIGINT", "SIGTERM", "SIGHUP", "SIGQUIT"];
if (process.platform !== "win32") {
  for (const sig of FORWARD) process.on(sig, () => child.kill(sig));
}

child.on("error", (err) => {
  console.error(`${NAME}: 실행하지 못했습니다: ${err.message}`);
  process.exit(1);
});
child.on("exit", (code, signal) => {
  if (signal && FORWARD.includes(signal)) {
    // 바이너리와 같은 신호로 끝나야 반복문 안에서 Ctrl+C를 눌렀을 때 셸도 반복문을 멈춘다.
    process.removeAllListeners(signal);
    process.kill(process.pid, signal);
  }
  if (signal) {
    // SIGPIPE·SIGUSR1 같은 신호를 자신에게 보내면 Node는 무시하거나 디버거를 열 뿐이라, 셸 관례대로 128+번호로 끝낸다.
    process.exit(128 + (os.constants.signals[signal] ?? 0));
  }
  process.exit(code ?? 1);
});
