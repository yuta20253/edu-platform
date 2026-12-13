#!/usr/bin/env node
// シンボルの照合: 実行計画書の要件台帳の各行について、シンボルが実装ファイルに宣言され、
// テスト関数（とサブテスト名）がテストファイルにあるかを確かめる。③にあるのに未実装、を見つけるため。
//
// 台帳の書式（実行計画書の「## 要件台帳」の最初の表）:
//   | ID | ③の記述 | 所在 | シンボル | 実装 | テスト | 状態 |
//   シンボルは `Name` か `型.メソッド`。無い行は「—」。実装とテストはファイルパス（go/ からの相対）を
//   バッククォートで書き、テストには `TestName` か `TestName/サブテスト名` を並べる。
//   状態は 未着手 / 実装済 / 保留（理由）/ ③に無い。
//
// 使い方:
//   node check-symbols.mjs --plan <実行計画書の作業ファイル> [--go-root go] [--stage plan]
//   --stage plan は計画の承認前に書式だけを確かめる（ファイルはまだ無いため）。
// 終了コード: 0 = 問題なし、1 = 食い違いあり、2 = 台帳を読み取れない
import { readFileSync, existsSync } from "node:fs";
import path from "node:path";
import { pathToFileURL } from "node:url";
import { scanLines, sectionRange, readTable, parseArgs, backticked } from "./lib.mjs";

const esc = (s) => s.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");

// Go のソースに name（または 型.メンバー）の宣言があるか。行単位の簡易な判定。
export function declares(src, symbol) {
  const lines = src.split("\n");
  const [recv, member] = symbol.includes(".") ? symbol.split(".", 2) : [null, symbol];
  const n = esc(member);
  if (recv) {
    const r = esc(recv);
    const method = new RegExp(`^func\\s*\\(\\s*\\w*\\s*\\*?${r}(?:\\[[^\\]]*\\])?\\s*\\)\\s*${n}\\s*[\\[(]`);
    if (lines.some((l) => method.test(l))) return true;
    let inType = false;
    const open = new RegExp(`^type\\s+${r}(?:\\[[^\\]]*\\])?\\s+(?:interface|struct)\\s*\\{\\s*$`);
    const memberLine = new RegExp(`^\\s+${n}\\b`);
    for (const l of lines) {
      if (open.test(l)) inType = true;
      else if (inType && /^\}/.test(l)) inType = false;
      else if (inType && memberLine.test(l)) return true;
    }
    return false;
  }
  const top = new RegExp(`^(?:func\\s+${n}\\s*[\\[(]|type\\s+${n}\\b|(?:const|var)\\s+${n}\\b)`);
  let group = false;
  const inGroup = new RegExp(`^\\t${n}\\b`);
  for (const l of lines) {
    if (top.test(l)) return true;
    if (/^(?:const|var|type)\s*\(\s*$/.test(l)) group = true;
    else if (group && /^\)/.test(l)) group = false;
    else if (group && inGroup.test(l)) return true;
  }
  return false;
}

const isGoFile = (s) => /\.go$/.test(s);

export function parseLedger(text) {
  const lines = text.split("\n");
  const meta = scanLines(lines);
  const range = sectionRange(lines, meta, /^#{2,3}\s+要件台帳/);
  if (!range) return null;
  const { header, rows } = readTable(lines, range);
  if (!header) return null;
  return rows.map((row) => {
    const tests = backticked(row["テスト"] ?? "");
    return {
      line: row._line,
      id: row["ID"] ?? "",
      quote: row["③の記述"] ?? "",
      where: row["所在"] ?? "",
      symbols: backticked(row["シンボル"] ?? ""),
      impl: backticked(row["実装"] ?? "").filter(isGoFile),
      testFiles: tests.filter(isGoFile),
      tests: tests.filter((t) => !isGoFile(t)),
      state: (row["状態"] ?? "").trim(),
    };
  });
}

function hasTest(src, name) {
  const [fn, ...sub] = name.split("/");
  if (!new RegExp(`^func\\s+${esc(fn)}\\s*\\(`, "m").test(src)) return false;
  return sub.every((s) => src.includes(`"${s}"`) || src.includes(`"${s.replace(/_/g, " ")}"`));
}

export function checkSymbols({ planText, goRoot, stage }) {
  const rows = parseLedger(planText);
  if (!rows) return { parseError: "実行計画書に「## 要件台帳」の表が無い", errors: [], held: [] };
  const errors = [];
  const held = [];
  const seen = new Set();
  for (const r of rows) {
    const id = r.id || `（${r.line}行目）`;
    if (seen.has(r.id)) errors.push(`${id}: ID が重複している`);
    seen.add(r.id);
    if (r.state.startsWith("保留")) {
      held.push(`${id} ${r.state}`);
      continue;
    }
    if (!/「.+」/.test(r.quote)) errors.push(`${id}: ③の記述に「」の引用が無い`);
    if (!r.where) errors.push(`${id}: 所在が無い`);
    if (r.impl.length === 0) errors.push(`${id}: 実装ファイルが無い`);
    if (r.testFiles.length === 0 || r.tests.length === 0) errors.push(`${id}: テストファイルかテスト関数が無い`);
    if (stage === "plan") continue;

    const read = (f) => {
      const p = path.join(goRoot, f);
      if (!existsSync(p)) {
        errors.push(`${id}: ファイルが無い ${f}`);
        return null;
      }
      return readFileSync(p, "utf8");
    };
    const implSrc = r.impl.map(read).filter((s) => s !== null);
    for (const s of r.symbols) {
      if (implSrc.length && !implSrc.some((src) => declares(src, s))) errors.push(`${id}: 宣言が見つからない ${s}`);
    }
    const testSrc = r.testFiles.map(read).filter((s) => s !== null);
    for (const t of r.tests) {
      if (testSrc.length && !testSrc.some((src) => hasTest(src, t))) errors.push(`${id}: テストが見つからない ${t}`);
    }
  }
  return { errors, held, total: rows.length };
}

function main() {
  const args = parseArgs(process.argv.slice(2));
  if (typeof args.plan !== "string") {
    console.error("使い方: node check-symbols.mjs --plan <実行計画書> [--go-root go] [--stage plan]");
    process.exit(2);
  }
  const goRoot = typeof args["go-root"] === "string" ? args["go-root"] : "go";
  const r = checkSymbols({ planText: readFileSync(args.plan, "utf8"), goRoot, stage: args.stage });
  if (r.parseError) {
    console.log(`読み取れない: ${r.parseError}`);
    process.exit(2);
  }
  console.log(`台帳: ${r.total}行 / 保留: ${r.held.length}行 / 段階: ${args.stage === "plan" ? "計画（書式のみ）" : "実装"}`);
  for (const h of r.held) console.log(`保留 ${h}`);
  for (const e of r.errors) console.log(`NG ${e}`);
  if (r.errors.length === 0) console.log("OK シンボルの照合に問題なし");
  process.exit(r.errors.length ? 1 : 0);
}

if (import.meta.url === pathToFileURL(process.argv[1]).href) main();
