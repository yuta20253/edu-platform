import { test } from "node:test";
import assert from "node:assert/strict";
import { parseSpec, parsePlan, checkScope, LIMIT } from "./check-scope.mjs";

const doc = (body) => `# 1. 機能概要\n\n本文\n\n# 2. ディレクトリ構成\n\n${body}\n\n# 3. Domain層設計\n\n\`\`\`\ninternal/x/domain/not_target.go\n\`\`\`\n`;

test("本書が担当するファイル一覧の見出しの下にあるパスを読む", () => {
  const r = parseSpec(doc("## 本書が担当するファイル一覧\n\n```\ninternal/a/usecase/list.go\ninternal/a/handler/h.go   # 説明\n```\n\n## 文書の分割\n\n```\ninternal/a/other.go\n```"));
  assert.equal(r.error, undefined);
  assert.deepEqual(r.files, ["internal/a/usecase/list.go", "internal/a/handler/h.go"]);
});

test("基盤編の「○○編（本書）の担当」だけを読み、他の編の担当は読まない", () => {
  const r = parseSpec(
    doc(
      "## 作成するファイル一覧（機能全体）\n\n### 基盤編（本書）の担当\n\n```\ninternal/auth/domain/entity/account.go\n\ninternal/shared/testdb/testdb.go\n```\n\n説明\n\n### セッション編の担当\n\n```\ninternal/auth/usecase/login.go\n```",
    ),
  );
  assert.deepEqual(r.files, ["internal/auth/domain/entity/account.go", "internal/shared/testdb/testdb.go"]);
});

test("コードブロック内の「# --- 本書（基盤編）が担当 ---」から次の区切りまでを読む", () => {
  const r = parseSpec(
    doc(
      "## 機能全体のファイル一覧と担当文書\n\n```\n# --- 本書（基盤編）が担当 ---\ninternal/qa/context.go          # NewContext\ninternal/qa/domain/errors.go\n\n# --- 2_問題参照 が担当 ---\ninternal/qa/usecase/list.go\n```",
    ),
  );
  assert.deepEqual(r.files, ["internal/qa/context.go", "internal/qa/domain/errors.go"]);
});

test("ツリー形式からパスを組み立てる", () => {
  const tree = [
    "```",
    "internal/user/",
    "├── context.go                    # Context",
    "├── application/",
    "│   ├── service.go",
    "│   └── dto.go",
    "└── infrastructure/",
    "    ├── model.go",
    "    └── contextadapter/",
    "        └── token_issuer.go       # 説明",
    "```",
    "",
    "```go",
    "package user // example.go",
    "```",
  ].join("\n");
  const r = parseSpec(doc(tree));
  assert.deepEqual(r.files, [
    "internal/user/context.go",
    "internal/user/application/service.go",
    "internal/user/application/dto.go",
    "internal/user/infrastructure/model.go",
    "internal/user/infrastructure/contextadapter/token_issuer.go",
  ]);
});

test("担当文書の列が「本書」の行だけを表から読む", () => {
  const r = parseSpec(
    doc(
      "## 機能全体のファイル一覧と担当文書\n\n|パス|担当文書|役割|\n|-|-|-|\n|`internal/m/context.go`|1（本書）。2がルートを加える|NewContext|\n|`internal/m/application/dto.go`|1（本書）|型|\n|`internal/m/presentation/handler.go`|2|Handler|",
    ),
  );
  assert.deepEqual(r.files, ["internal/m/context.go", "internal/m/application/dto.go"]);
});

test("担当の列が無い表は、1列目のパスをすべて読む", () => {
  const r = parseSpec(doc("## 作成するファイル一覧\n\n|パス|内容|\n|-|-|\n|`internal/t/handler/h.go`|Handler|\n|`internal/t/routes.go`|ルート|"));
  assert.deepEqual(r.files, ["internal/t/handler/h.go", "internal/t/routes.go"]);
});

test("1列目の見出しがパスやファイルでない表（使う実装と定義元など）は読まない", () => {
  const r = parseSpec(doc("## 作成するファイル一覧\n\n```\ninternal/c/show.go\n```\n\n|使う実装|定義元|\n|-|-|\n|`routes.go`（ルート登録）|コース参照機能③|"));
  assert.deepEqual(r.files, ["internal/c/show.go"]);
});

test("直前の文が他の文書の担当を示すコードブロックは読まない", () => {
  const r = parseSpec(
    doc(
      "## 作成するファイル一覧\n\n本書が担当するものは以下の1である。\n\n```\ninternal/c/list.go\n```\n\n単元参照機能が担当するものは以下の1である（単元参照機能③）。\n\n```\ninternal/c/show_unit.go\n```",
    ),
  );
  assert.deepEqual(r.files, ["internal/c/list.go"]);
});

test("「既存ディレクトリ（…本書では変更しない）」の節は読まない", () => {
  const r = parseSpec(doc("## 既存ディレクトリ（他の仕様書で作成済み、本書では変更しない）\n\n```\ninternal/i/existing.go\n```\n\n## 本書が追加するファイル一覧\n\n```\ninternal/i/new.go\n```"));
  assert.deepEqual(r.files, ["internal/i/new.go"]);
});

test("他の編の担当だけがあり本書の担当が特定できなければエラーにする", () => {
  const r = parseSpec(doc("### セッション編の担当\n\n```\ninternal/auth/usecase/login.go\n```"));
  assert.match(r.error, /本書の担当/);
});

test("担当がディレクトリ単位の表でパスが読めなければエラーにする", () => {
  const r = parseSpec(doc("## 本書が担当するファイル\n\n|文書|担当するファイル|\n|-|-|\n|`_1_Domain.md`|`domain/`配下のすべて|"));
  assert.match(r.error, /読み取れない/);
});

test("2章が無ければエラーにする", () => {
  assert.match(parseSpec("# 1. 概要\n").error, /2\. ディレクトリ構成/);
});

const plan = (targets, existing = "") =>
  `# 実行計画書\n\n## 対象ファイル\n\n\`\`\`\n${targets.join("\n")}\n\`\`\`\n${existing ? `\n## 既存ファイルの変更\n\n\`\`\`\n${existing}\n\`\`\`\n` : ""}\n## 要件台帳\n`;

test("parsePlan は対象ファイルと既存ファイルの変更を読み、go/ を外す", () => {
  const p = parsePlan(plan(["go/internal/a/x.go", "internal/a/x_test.go  # Red→Green"], "internal/shared/config/config.go   # ③「13.」"));
  assert.deepEqual(p.targets, ["internal/a/x.go", "internal/a/x_test.go"]);
  assert.deepEqual(p.existing, ["internal/shared/config/config.go"]);
});

const specText = doc("## 本書が担当するファイル一覧\n\n```\ninternal/a/x.go\ninternal/a/y.go\n```\n\n設定は `internal/shared/config/config.go` に加える。");

test("③の担当と計画が一致し、テストが対応していれば通る", () => {
  const r = checkScope({ specText, planText: plan(["internal/a/x.go", "internal/a/x_test.go", "internal/a/y.go"], "internal/shared/config/config.go") });
  assert.deepEqual(r.errors, []);
  assert.equal(r.count, 4);
});

test("③の担当外のファイルと、計画に無い担当ファイルを挙げる", () => {
  const r = checkScope({ specText, planText: plan(["internal/a/x.go", "internal/b/z.go"]) });
  assert.ok(r.errors.some((e) => e.includes("internal/b/z.go") && e.includes("担当外")));
  assert.ok(r.errors.some((e) => e.includes("internal/a/y.go") && e.includes("計画に無い")));
});

test("対象ファイルのどれとも同じディレクトリに無いテストを挙げる", () => {
  const r = checkScope({ specText, planText: plan(["internal/a/x.go", "internal/a/y.go", "internal/c/c_test.go"]) });
  assert.ok(r.errors.some((e) => e.includes("internal/c/c_test.go")));
});

test("③の本文に無い既存ファイルの変更を挙げる", () => {
  const r = checkScope({ specText, planText: plan(["internal/a/x.go", "internal/a/y.go"], "cmd/server/main.go") });
  assert.ok(r.errors.some((e) => e.includes("cmd/server/main.go") && e.includes("③")));
});

test(`テスト込みで${LIMIT}を超えたら挙げる`, () => {
  const files = Array.from({ length: LIMIT + 1 }, (_, i) => `internal/a/f${i}.go`);
  const big = doc(`## 本書が担当するファイル一覧\n\n\`\`\`\n${files.join("\n")}\n\`\`\``);
  const r = checkScope({ specText: big, planText: plan(files) });
  assert.ok(r.errors.some((e) => e.includes(String(LIMIT))));
});

test("利用者が承認した上限を limit で渡せば、その件数までは通す", () => {
  const files = Array.from({ length: LIMIT + 1 }, (_, i) => `internal/a/f${i}.go`);
  const big = doc(`## 本書が担当するファイル一覧\n\n\`\`\`\n${files.join("\n")}\n\`\`\``);
  assert.deepEqual(checkScope({ specText: big, planText: plan(files), limit: LIMIT + 1 }).errors, []);
  assert.equal(checkScope({ specText: big, planText: plan(files), limit: LIMIT }).errors.length, 1);
});

test("差分に計画外の go/ のファイルがあれば挙げる", () => {
  const r = checkScope({
    specText,
    planText: plan(["internal/a/x.go", "internal/a/y.go"], "internal/shared/config/config.go"),
    diffFiles: ["go/internal/a/x.go", "go/internal/shared/config/config.go", "go/internal/z/extra.go", "go/go.sum"],
  });
  assert.deepEqual(
    r.errors.filter((e) => e.includes("計画外")),
    ["計画外の変更: internal/z/extra.go", "計画外の変更: go.sum"],
  );
});

test("③が読めなければ parseError を返す", () => {
  const r = checkScope({ specText: "# 1.\n", planText: plan(["internal/a/x.go"]) });
  assert.match(r.parseError, /ディレクトリ構成/);
});
