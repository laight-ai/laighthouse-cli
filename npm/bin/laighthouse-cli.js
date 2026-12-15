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

// 래퍼만 신호를 받아도(타임아웃·프로세스 관리자) 바이너리가 고아로 남지 않게 신호를 넘긴다.
const child = spawn(bin, process.argv.slice(2), { stdio: "inherit" });
for (const sig of ["SIGINT", "SIGTERM", "SIGHUP"]) {
  process.on(sig, () => child.kill(sig));
}
child.on("error", (err) => {
  console.error(`${NAME}: 실행하지 못했습니다: ${err.message}`);
  process.exit(1);
});
child.on("exit", (code, signal) => {
  // Node는 SIGPIPE 같은 신호를 무시해 자신에게 다시 보내도 끝나지 않으므로, 셸 관례대로 128+번호로 끝낸다.
  process.exit(signal ? 128 + (os.constants.signals[signal] ?? 0) : (code ?? 1));
});
