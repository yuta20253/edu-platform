import { test } from "node:test";
import assert from "node:assert/strict";
import { mkdtempSync, mkdirSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import path from "node:path";
import { parseLocation, findQuote, collectClaims, checkQuotes } from "./check-quotes.mjs";

test("parseLocation はファイル・節名・行・行の範囲を読む", () => {
  assert.deepEqual(parseLocation("③「6. Application層設計」L120"), { file: "③", section: "6. Application層設計", from: 120, to: 120 });
  assert.deepEqual(parseLocation("go/internal/a/u.go:12-15"), { file: "go/internal/a/u.go", section: null, from: 12, to: 15 });
  assert.deepEqual(parseLocation("認証機能_Go実装仕様書_1_基盤.md L8-L9"), { file: "認証機能_Go実装仕様書_1_基盤.md", section: null, from: 8, to: 9 });
  assert.deepEqual(parseLocation("規約/Gin規約.md「3. ミドルウェア」"), { file: "規約/Gin規約.md", section: "3. ミドルウェア", from: null, to: null });
});

const DOC = ["# 5. 概要", "", "前置き", "", "# 6. Application層設計", "", "注文が未確定のときだけ", "更新する。", "", "| 項目 | 値 |", "|-|-|", "| 状態 | `422` |", "", "# 7. 次"].join("\n");

test("findQuote は改行と空白の違いを無視して原文を探し、行番号を返す", () => {
  assert.deepEqual(findQuote(DOC, "注文が未確定のときだけ 更新する。", {}), { ok: true, lines: [7] });
});

test("findQuote は節と行を確かめる", () => {
  assert.equal(findQuote(DOC, "更新する。", { section: "6. Application層設計", from: 8, to: 8 }).ok, true);
  assert.match(findQuote(DOC, "前置き", { section: "6. Application層設計" }).reason, /節/);
  assert.match(findQuote(DOC, "更新する。", { from: 20, to: 20 }).reason, /8行目/);
  assert.match(findQuote(DOC, "存在しない文", {}).reason, /見つからない/);
  assert.match(findQuote(DOC, "x", { section: "9. 無い節" }).reason, /節が無い/);
});

test("findQuote は … で区切った部分を順に探す", () => {
  assert.equal(findQuote(DOC, "注文が…更新する。", {}).ok, true);
  assert.equal(findQuote(DOC, "更新する。…注文が", {}).ok, false);
});

const FINDINGS = `# 認証機能 整合チェック 第1回

### C-01 [要修正] ステータスが違う
- ③の記述: 「| 状態 | \`422\` |」 — ③「6. Application層設計」L12
- 根拠: 「注文が未確定のときだけ」 — 規約/x.md「6. Application層設計」L7
- 食い違い: 説明

### C-02 [要確認] 根拠の無い指摘
- ③の記述: 「前置き」 — ③ L3
- 食い違い: 説明

## 要件台帳

| ID | ③の記述 | 所在 | シンボル | 実装 | テスト | 状態 |
|-|-|-|-|-|-|-|
| L-01 | 「更新する。」 | ③「6. Application層設計」L8 | — | | | 未着手 |
`;

test("collectClaims は指摘ごとの引用と、台帳の引用を集める", () => {
  const { claims, findings } = collectClaims(FINDINGS);
  assert.deepEqual(
    claims.map((c) => [c.id, c.label, c.location.file]),
    [
      ["C-01", "③の記述", "③"],
      ["C-01", "根拠", "規約/x.md"],
      ["C-02", "③の記述", "③"],
      ["L-01", "③の記述", "③"],
    ],
  );
  assert.deepEqual(findings, ["C-01", "C-02"]);
  assert.equal(claims[0].quote, "| 状態 | `422` |");
});

function workspace() {
  const root = mkdtempSync(path.join(tmpdir(), "quotes-"));
  mkdirSync(path.join(root, "docs/規約"), { recursive: true });
  writeFileSync(path.join(root, "docs/③.md"), DOC);
  writeFileSync(path.join(root, "docs/規約/x.md"), DOC);
  return root;
}

test("checkQuotes は根拠の無い指摘と、見つからない引用を挙げる", () => {
  const root = workspace();
  const r = checkQuotes({ text: FINDINGS, docsDir: path.join(root, "docs"), repoRoot: root, aliases: { "③": path.join(root, "docs/③.md") } });
  assert.deepEqual(r.errors, ["C-02: 「根拠:」の引用が無い。根拠を示せないものは指摘にせず未決事項にする"]);
  assert.equal(r.checked, 4);
});

test("checkQuotes はファイルが見つからなければ挙げる", () => {
  const root = workspace();
  const r = checkQuotes({ text: "### C-09 x\n- 根拠: 「a」 — 無い.md L1\n", docsDir: path.join(root, "docs"), repoRoot: root, aliases: {} });
  assert.match(r.errors[0], /C-09.*無い\.md/);
});

test("checkQuotes は所在の無い引用を挙げる", () => {
  const root = workspace();
  const r = checkQuotes({ text: "### C-10 x\n- 根拠: 「a」\n", docsDir: path.join(root, "docs"), repoRoot: root, aliases: {} });
  assert.match(r.errors[0], /C-10.*所在/);
});
