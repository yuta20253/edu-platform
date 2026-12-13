import { test } from "node:test";
import assert from "node:assert/strict";
import { scanLines, sectionRange, readQuote, parseArgs, normalize } from "./lib.mjs";

test("scanLines はコードブロックの内外と言語を区別する", () => {
  const lines = ["a", "```go", "x", "```", "```", "y", "```"];
  const meta = scanLines(lines);
  assert.deepEqual(
    meta.map((m) => [m.inFence, m.lang, m.fenceLine]),
    [
      [false, "", false],
      [false, "", true],
      [true, "go", false],
      [false, "", true],
      [false, "", true],
      [true, "", false],
      [false, "", true],
    ],
  );
});

test("scanLines は ~~~ のブロックを ``` では閉じない", () => {
  const meta = scanLines(["~~~markdown", "```", "x", "```", "~~~", "y"]);
  assert.deepEqual(
    meta.map((m) => m.inFence),
    [false, true, true, true, false, false],
  );
});

test("sectionRange はコードブロック内の # を見出しと扱わない", () => {
  const lines = ["# 1. 概要", "# 2. ディレクトリ構成", "```", "# --- 本書 ---", "```", "本文", "# 3. Domain"];
  const meta = scanLines(lines);
  assert.deepEqual(sectionRange(lines, meta, /^# 2\.\s*ディレクトリ構成/), [1, 6]);
  assert.equal(sectionRange(lines, meta, /^# 9\./), null);
});

test("readQuote は入れ子の「」を含めて対応する閉じ括弧まで読む", () => {
  const s = "- 根拠: 「②「19. API仕様」を参照する」 — x.md「1. 概要」L3";
  const q = readQuote(s, s.indexOf("「"));
  assert.equal(q.text, "②「19. API仕様」を参照する");
  assert.equal(s.slice(q.end).trim(), "— x.md「1. 概要」L3");
});

test("readQuote は閉じていなければ null を返す", () => {
  assert.equal(readQuote("「閉じない", 0), null);
});

test("normalize は空白の連続を1つにし、前後を削る", () => {
  assert.equal(normalize("  a \n\t b  "), "a b");
});

test("parseArgs は --name value と繰り返しと位置引数を読む", () => {
  const a = parseArgs(["file.md", "--docs", "d", "--alias", "③=x.md", "--alias", "②=y.md", "--diff"]);
  assert.deepEqual(a._, ["file.md"]);
  assert.equal(a.docs, "d");
  assert.deepEqual(a.alias, ["③=x.md", "②=y.md"]);
  assert.equal(a.diff, true);
});
