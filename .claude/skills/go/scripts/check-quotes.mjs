#!/usr/bin/env node
// 引用の照合: 整合チェック・レビューの指摘・要件台帳に書いた引用が、引用元に原文のまま、
// 書いた節と行にあるかを確かめる。推測の混入や引用の捏造を、人が目で見る前に落とすため。
//
// 指摘の書式（見出しの先頭が C-01 / F-01 / N-01 などの ID）:
//   ### C-03 [要修正] 見出し
//   - ③の記述: 「原文」 — ③「6. Application層設計」L123
//   - 根拠: 「原文」 — 規約/Gin規約.md「3. ミドルウェア」L40 または go/internal/x.go:12
// 各指摘には「根拠:」の引用が1つ以上要る。要件台帳は「③の記述」と「所在」の列を照合する。
// 原文の一部を省くときは … でつなぐ（前後の部分を順に探す）。
//
// 使い方:
//   node check-quotes.mjs <照合する Markdown> --docs <作業フォルダ> [--alias ③=<パス> ...]
//   所在のファイルは、--alias の名前、リポジトリのルートからのパス、作業フォルダからのパス、
//   作業フォルダ内のファイル名（.md は省略可）の順に探す。
// 終了コード: 0 = 問題なし、1 = 食い違いあり、2 = 使い方の誤り
import { readFileSync, existsSync, readdirSync, statSync } from "node:fs";
import path from "node:path";
import { pathToFileURL } from "node:url";
import { scanLines, headings, sectionRange, readQuote, readTable, parseArgs } from "./lib.mjs";

export function parseLocation(raw) {
  const s = raw.trim();
  const code = s.match(/^([^「\s]+):(\d+)(?:-(\d+))?$/);
  if (code) return { file: code[1], section: null, from: +code[2], to: +(code[3] ?? code[2]) };
  let file = s;
  let section = null;
  let rest = "";
  const open = s.indexOf("「");
  if (open >= 0) {
    file = s.slice(0, open).trim();
    const q = readQuote(s, open);
    if (q) {
      section = q.text;
      rest = s.slice(q.end);
    }
  } else {
    const m = s.match(/^(.*?)\s+(L\d.*)$/);
    if (m) [file, rest] = [m[1], m[2]];
  }
  const l = rest.match(/L(\d+)(?:\s*[-–〜]\s*L?(\d+))?/);
  return { file, section, from: l ? +l[1] : null, to: l ? +(l[2] ?? l[1]) : null };
}

// 空白をすべて除いた文字列と、その各文字の元の行番号（1 始まり）。
function squash(text) {
  let s = "";
  const lineOf = [];
  let line = 1;
  for (const ch of text) {
    if (ch === "\n") line++;
    if (/\s/.test(ch)) continue;
    s += ch;
    lineOf.push(line);
  }
  return { s, lineOf };
}

export function findQuote(text, quote, { section = null, from = null, to = null }) {
  const lines = text.split("\n");
  let range = null;
  if (section) {
    const meta = scanLines(lines);
    const want = section.replace(/\s+/g, "");
    const h = headings(lines, meta).find((x) => x.text.replace(/\s+/g, "").includes(want));
    if (!h) return { ok: false, reason: `節が無い: 「${section}」` };
    const r = sectionRange(lines, meta, new RegExp(`^${lines[h.index].replace(/[.*+?^${}()|[\]\\]/g, "\\$&")}$`));
    range = [r[0] + 1, r[1]];
  }
  const parts = quote.split(/…|\.\.\./).map((p) => p.replace(/\s+/g, "")).filter(Boolean);
  if (parts.length === 0) return { ok: false, reason: "引用が空" };
  const { s, lineOf } = squash(text);
  const hits = [];
  for (let at = s.indexOf(parts[0]); at >= 0; at = s.indexOf(parts[0], at + 1)) {
    let end = at + parts[0].length;
    let ok = true;
    for (const p of parts.slice(1)) {
      const k = s.indexOf(p, end);
      if (k < 0) {
        ok = false;
        break;
      }
      end = k + p.length;
    }
    if (ok) hits.push([lineOf[at], lineOf[end - 1]]);
  }
  if (hits.length === 0) return { ok: false, reason: "引用が見つからない" };
  let inSection = hits;
  if (range) {
    inSection = hits.filter(([a, b]) => a >= range[0] && b <= range[1]);
    if (inSection.length === 0) return { ok: false, reason: `節「${section}」の外にある（${hits[0][0]}行目）` };
  }
  let good = inSection;
  if (from !== null) {
    good = inSection.filter(([a, b]) => b >= from - 2 && a <= to + 2);
    if (good.length === 0) return { ok: false, reason: `行が違う（実際は ${inSection.map(([a]) => a).join("・")}行目）` };
  }
  return { ok: true, lines: good.map(([a]) => a) };
}

function claimFrom(rest, base) {
  const open = rest.indexOf("「");
  if (open !== 0) return null;
  const q = readQuote(rest, open);
  if (!q) return null;
  const after = rest.slice(q.end).trim();
  const loc = /^[—―–-]/.test(after) ? after.replace(/^[—―–-]+\s*/, "") : "";
  return { ...base, quote: q.text, locationRaw: loc, location: loc ? parseLocation(loc) : null };
}

export function collectClaims(text) {
  const lines = text.split("\n");
  const meta = scanLines(lines);
  const claims = [];
  const findings = [];
  let current = null;
  const hs = headings(lines, meta);
  lines.forEach((line, i) => {
    const h = hs.find((x) => x.index === i);
    if (h) {
      const m = h.text.match(/^([A-Z]+-\d+)\b/);
      if (m) {
        current = { id: m[1], level: h.level };
        findings.push(m[1]);
      } else if (current && h.level <= current.level) current = null;
      return;
    }
    if (!current || meta[i].inFence) return;
    const item = line.match(/^\s*[-*]\s*([^:：「]+?)\s*[:：]\s*(.*)$/);
    if (!item) return;
    const c = claimFrom(item[2].trim(), { id: current.id, label: item[1], line: i + 1 });
    if (c) claims.push(c);
  });

  const ledger = sectionRange(lines, meta, /^#{2,3}\s+要件台帳/);
  if (ledger) {
    for (const row of readTable(lines, ledger).rows) {
      const cell = (row["③の記述"] ?? "").trim();
      const q = cell.startsWith("「") ? readQuote(cell, 0) : null;
      if (!q) continue;
      const loc = (row["所在"] ?? "").trim();
      claims.push({ id: row["ID"], label: "③の記述", line: row._line, quote: q.text, locationRaw: loc, location: loc ? parseLocation(loc) : null });
    }
  }
  return { claims, findings };
}

function findByName(dir, name) {
  if (!dir || !existsSync(dir)) return null;
  for (const e of readdirSync(dir)) {
    const p = path.join(dir, e);
    if (statSync(p).isDirectory()) {
      const r = findByName(p, name);
      if (r) return r;
    } else if (e === name || e === `${name}.md`) return p;
  }
  return null;
}

function resolve(file, { docsDir, repoRoot, aliases }) {
  if (aliases[file]) return aliases[file];
  for (const base of [repoRoot, docsDir]) {
    if (base && file.includes("/") && existsSync(path.join(base, file))) return path.join(base, file);
  }
  return findByName(docsDir, path.basename(file));
}

export function checkQuotes({ text, docsDir, repoRoot, aliases }) {
  const { claims, findings } = collectClaims(text);
  const errors = [];
  for (const id of findings) {
    if (!claims.some((c) => c.id === id && c.label.startsWith("根拠"))) {
      errors.push(`${id}: 「根拠:」の引用が無い。根拠を示せないものは指摘にせず未決事項にする`);
    }
  }
  const cache = new Map();
  for (const c of claims) {
    if (!c.location || !c.location.file) {
      errors.push(`${c.id}: ${c.label} の所在が無い（${c.line}行目）`);
      continue;
    }
    const p = resolve(c.location.file, { docsDir, repoRoot, aliases });
    if (!p) {
      errors.push(`${c.id}: ${c.label} の引用元が見つからない: ${c.location.file}`);
      continue;
    }
    if (!cache.has(p)) cache.set(p, readFileSync(p, "utf8"));
    const r = findQuote(cache.get(p), c.quote, c.location);
    if (!r.ok) errors.push(`${c.id}: ${c.label} ${r.reason} — ${c.locationRaw}`);
  }
  return { errors, checked: claims.length, findings: findings.length };
}

function main() {
  const args = parseArgs(process.argv.slice(2));
  const target = args._[0];
  if (!target || typeof args.docs !== "string") {
    console.error("使い方: node check-quotes.mjs <Markdown> --docs <作業フォルダ> [--alias ③=<パス> ...]");
    process.exit(2);
  }
  const aliases = {};
  for (const a of [].concat(args.alias ?? [])) {
    const k = String(a).indexOf("=");
    if (k > 0) aliases[a.slice(0, k)] = a.slice(k + 1);
  }
  const r = checkQuotes({ text: readFileSync(target, "utf8"), docsDir: args.docs, repoRoot: process.cwd(), aliases });
  console.log(`指摘: ${r.findings}件 / 照合した引用: ${r.checked}件`);
  for (const e of r.errors) console.log(`NG ${e}`);
  if (r.errors.length === 0) console.log("OK 引用の照合に問題なし");
  process.exit(r.errors.length ? 1 : 0);
}

if (import.meta.url === pathToFileURL(process.argv[1]).href) main();
