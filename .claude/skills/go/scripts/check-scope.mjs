#!/usr/bin/env node
// 範囲の照合: 実行計画書の対象ファイルが、指定した③（編）の担当ファイルと一致するか、
// テスト込みの件数が上限以内か、作業ブランチの差分に計画外の go/ の変更が無いかを確かめる。
//
// 使い方:
//   node check-scope.mjs --spec <③の作業ファイル> --plan <実行計画書の作業ファイル> [--diff <基点>] [--max <件数>]
//   --max は、上限を超えることを利用者が承認したときだけ渡す（承認は実行計画書の「概要」に記録する）。
// 終了コード: 0 = 問題なし、1 = 食い違いあり、2 = ③か計画書を読み取れない（人に一覧を確認する）
import { readFileSync } from "node:fs";
import { execFileSync } from "node:child_process";
import { pathToFileURL } from "node:url";
import { scanLines, headings, sectionRange, parseArgs, tableCells, isSeparatorRow, backticked } from "./lib.mjs";

export const LIMIT = 35;
const GO_PATH = /^[\w./-]+\.go$/;
// ③に書かれていなくても、依存の追加で変わってよいファイル。件数には数えない。
const MODULE_FILES = new Set(["go.mod", "go.sum"]);

const stripGo = (p) => p.replace(/^\.?\/?go\//, "");
const isTest = (p) => p.endsWith("_test.go");
const dirOf = (p) => p.slice(0, p.lastIndexOf("/") + 1);

// ブロックの直前の文が「担当」を述べ、「本書」を含まなければ、他の文書の担当の一覧とみなす。
function ownedByOther(lines, meta, fenceIndex) {
  for (let j = fenceIndex - 1; j >= 0; j--) {
    if (meta[j].inFence || meta[j].fenceLine) return false;
    const t = lines[j].trim();
    if (!t) continue;
    if (/^#/.test(t)) return false;
    return /担当/.test(t) && !/本書/.test(t);
  }
  return false;
}

// コードブロックの行から、パスの列挙とツリー形式の両方を読む。
function filesFromFences(lines, meta, a, b) {
  const out = [];
  let root = "";
  let stack = [];
  let skip = false;
  for (let i = a; i < b; i++) {
    const m = meta[i];
    if (m.fenceLine && i + 1 < lines.length && meta[i + 1].inFence) skip = ownedByOther(lines, meta, i);
    if (skip && m.inFence) continue;
    if (!m.inFence) {
      root = "";
      stack = [];
      continue;
    }
    if (m.lang && !["text", "plaintext", "txt"].includes(m.lang)) continue;
    const raw = lines[i];
    if (/^\s*#/.test(raw)) continue;
    const line = raw.replace(/\s+#.*$/, "");
    const t = line.match(/^((?:│ {3}| {4})*)(?:├──|└──)\s*(\S+)/);
    if (t) {
      const depth = t[1].length / 4;
      stack = stack.slice(0, depth);
      stack[depth] = t[2];
      if (t[2].endsWith(".go")) out.push(stripGo(root + stack.join("")));
      continue;
    }
    const p = line.trim();
    if (/^[\w./-]+\/$/.test(p)) {
      root = p;
      stack = [];
    } else if (GO_PATH.test(p)) out.push(stripGo(p));
  }
  return out;
}

// 表の1列目のパスを読む。「担当」の列があれば、その列が「本書」の行だけを読む。
function filesFromTables(lines, meta, a, b) {
  const out = [];
  let header = null;
  for (let i = a; i < b; i++) {
    const cells = meta[i].inFence ? null : tableCells(lines[i]);
    if (!cells) {
      header = null;
      continue;
    }
    if (!header) {
      header = cells;
      continue;
    }
    if (isSeparatorRow(cells)) continue;
    if (!/パス|ファイル/.test(header[0] ?? "")) continue;
    const owner = header.findIndex((h) => /担当/.test(h) && !/ファイル/.test(h));
    if (owner >= 0 && !/本書/.test(cells[owner] ?? "")) continue;
    for (const p of backticked(cells[0] ?? "")) if (GO_PATH.test(p)) out.push(stripGo(p));
  }
  return out;
}

export function parseSpec(text) {
  const lines = text.split("\n");
  const meta = scanLines(lines);
  const sec = sectionRange(lines, meta, /^#\s+2\.\s*ディレクトリ構成/);
  if (!sec) return { error: "③に「2. ディレクトリ構成」の節が無い" };
  const [s, e] = sec;
  const hs = headings(lines, meta).filter((h) => h.index > s && h.index < e);
  const end = (h) => (hs.find((x) => x.index > h.index && x.level <= h.level) ?? { index: e }).index;

  let ranges;
  const own = hs.find((h) => /本書/.test(h.text) && /担当/.test(h.text) && !/エンドポイント/.test(h.text));
  const comments = [];
  for (let i = s; i < e; i++) if (meta[i].inFence && /^\s*#\s*-{3}.*-{3}\s*$/.test(lines[i])) comments.push(i);
  const ownComment = comments.find((i) => /本書/.test(lines[i]));

  if (own) ranges = [[own.index + 1, end(own)]];
  else if (ownComment !== undefined) {
    let stop = comments.find((i) => i > ownComment) ?? e;
    for (let i = ownComment + 1; i < stop; i++) if (meta[i].fenceLine) stop = i;
    ranges = [[ownComment + 1, stop]];
  } else {
    const others = hs.some((h) => /の担当$/.test(h.text)) || comments.some((i) => /担当/.test(lines[i]));
    if (others) return { error: "他の編の担当はあるが、本書の担当が特定できない" };
    ranges = [[s + 1, e]];
    for (const h of hs.filter((x) => /既存/.test(x.text))) {
      const he = end(h);
      ranges = ranges.flatMap(([a, b]) => (h.index >= b || he <= a ? [[a, b]] : [[a, h.index], [he, b]].filter(([p, q]) => q > p)));
    }
  }

  const files = [];
  for (const [a, b] of ranges) files.push(...filesFromFences(lines, meta, a, b), ...filesFromTables(lines, meta, a, b));
  const unique = [...new Set(files)];
  if (unique.length === 0) return { error: "本書の担当ファイルを読み取れない（ディレクトリ単位の表など）" };
  return { files: unique };
}

function fencedPaths(lines, meta, range) {
  if (!range) return [];
  const out = [];
  for (let i = range[0]; i < range[1]; i++) {
    if (!meta[i].inFence) continue;
    const p = lines[i].replace(/\s+#.*$/, "").trim();
    if (p && !p.startsWith("#")) out.push(stripGo(p));
  }
  return out;
}

export function parsePlan(text) {
  const lines = text.split("\n");
  const meta = scanLines(lines);
  return {
    targets: fencedPaths(lines, meta, sectionRange(lines, meta, /^##\s+対象ファイル/)),
    existing: fencedPaths(lines, meta, sectionRange(lines, meta, /^##\s+既存ファイルの変更/)),
  };
}

export function checkScope({ specText, planText, diffFiles, limit = LIMIT }) {
  const spec = parseSpec(specText);
  if (spec.error) return { parseError: spec.error, errors: [], count: 0 };
  const { targets, existing } = parsePlan(planText);
  if (targets.length === 0) return { parseError: "実行計画書の「## 対象ファイル」にパスが無い", errors: [], count: 0 };

  const errors = [];
  const owned = new Set(spec.files);
  const planned = new Set([...targets, ...existing]);
  const implDirs = new Set([...targets, ...existing].filter((p) => !isTest(p)).map(dirOf));

  for (const p of targets) {
    if (isTest(p)) {
      if (!implDirs.has(dirOf(p))) errors.push(`対応する実装ファイルが無いテスト: ${p}`);
    } else if (!owned.has(p)) errors.push(`③の担当外: ${p}`);
  }
  for (const p of spec.files) if (!targets.includes(p)) errors.push(`③の担当だが計画に無い: ${p}`);
  for (const p of existing) {
    if (MODULE_FILES.has(p)) continue;
    if (!specText.includes(p)) errors.push(`③の本文に無い既存ファイルの変更: ${p}`);
  }

  const count = [...planned].filter((p) => !MODULE_FILES.has(p)).length;
  if (count > limit) errors.push(`テスト込みで${count}件。上限の${limit}を超えている`);

  for (const f of diffFiles ?? []) {
    const p = stripGo(f);
    if (!planned.has(p)) errors.push(`計画外の変更: ${p}`);
  }
  return { errors, count, limit, specFiles: spec.files };
}

function main() {
  const args = parseArgs(process.argv.slice(2));
  if (typeof args.spec !== "string" || typeof args.plan !== "string") {
    console.error("使い方: node check-scope.mjs --spec <③> --plan <実行計画書> [--diff <基点>] [--max <件数>]");
    process.exit(2);
  }
  let diffFiles;
  if (args.diff) {
    const base = typeof args.diff === "string" ? args.diff : "origin/main";
    diffFiles = execFileSync("git", ["diff", "--name-only", `${base}...HEAD`, "--", "go/"], { encoding: "utf8" })
      .split("\n")
      .filter(Boolean);
  }
  const limit = args.max === undefined ? LIMIT : Number(args.max);
  if (!Number.isInteger(limit) || limit < 1) {
    console.error("--max には正の整数を渡す");
    process.exit(2);
  }
  const r = checkScope({ specText: readFileSync(args.spec, "utf8"), planText: readFileSync(args.plan, "utf8"), diffFiles, limit });
  if (r.parseError) {
    console.log(`読み取れない: ${r.parseError}`);
    console.log("③の担当ファイルの一覧を人に確認してから進める。");
    process.exit(2);
  }
  console.log(`③の担当: ${r.specFiles.length}件 / 計画（テスト込み）: ${r.count}件 / 上限: ${r.limit}件${r.limit !== LIMIT ? "（承認済みの超過）" : ""}`);
  for (const e of r.errors) console.log(`NG ${e}`);
  if (r.errors.length === 0) console.log("OK 範囲の照合に問題なし");
  process.exit(r.errors.length ? 1 : 0);
}

if (import.meta.url === pathToFileURL(process.argv[1]).href) main();
