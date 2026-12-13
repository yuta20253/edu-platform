import { test } from "node:test";
import assert from "node:assert/strict";
import { mkdtempSync, mkdirSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import path from "node:path";
import { declares, parseLedger, checkSymbols } from "./check-symbols.mjs";

const SRC = `package auth

import "errors"

var ErrOrderNotFound = errors.New("x")

const (
\tMaxAttempts = 5
\tminLen      = 8
)

type (
\tOrderCode string
)

type OrderRepository interface {
\tUpdateStatusIfPending(ctx context.Context, id uint) (bool, error)
}

type Order struct {
\tNote string
}

type CancelOrderUseCase struct{ repo OrderRepository }

func NewCancelOrderUseCase(r OrderRepository) *CancelOrderUseCase { return nil }

func (u *CancelOrderUseCase) Execute(ctx context.Context) error { return nil }

func (g Generic[T]) Get() T { var z T; return z }
`;

test("declares は関数・型・変数・定数・グループ内の宣言を見つける", () => {
  for (const s of ["ErrOrderNotFound", "MaxAttempts", "minLen", "OrderCode", "OrderRepository", "NewCancelOrderUseCase", "CancelOrderUseCase"]) {
    assert.ok(declares(SRC, s), s);
  }
  assert.equal(declares(SRC, "Execute"), false);
  assert.equal(declares(SRC, "Missing"), false);
});

test("declares は 型.メソッド をメソッド・インターフェースのメソッド・フィールドとして見つける", () => {
  assert.ok(declares(SRC, "CancelOrderUseCase.Execute"));
  assert.ok(declares(SRC, "OrderRepository.UpdateStatusIfPending"));
  assert.ok(declares(SRC, "Order.Note"));
  assert.ok(declares(SRC, "Generic.Get"));
  assert.equal(declares(SRC, "Order.Execute"), false);
});

const ledger = (rows) =>
  `# 計画\n\n## 要件台帳\n\n| ID | ③の記述 | 所在 | シンボル | 実装 | テスト | 状態 |\n|-|-|-|-|-|-|-|\n${rows.join("\n")}\n\n## 次\n`;

test("parseLedger は台帳の行をセルに分け、バッククォートの語を取り出す", () => {
  const rows = parseLedger(
    ledger(["| L-01 | 「条件付きで更新する」 | ③「6. Application層設計」L120 | `CancelOrderUseCase.Execute`、`ErrOrderNotFound` | `internal/a/u.go` | `internal/a/u_test.go` `TestExecute/二重取り消し` | 実装済 |"]),
  );
  assert.equal(rows.length, 1);
  assert.deepEqual(rows[0].symbols, ["CancelOrderUseCase.Execute", "ErrOrderNotFound"]);
  assert.deepEqual(rows[0].impl, ["internal/a/u.go"]);
  assert.deepEqual(rows[0].testFiles, ["internal/a/u_test.go"]);
  assert.deepEqual(rows[0].tests, ["TestExecute/二重取り消し"]);
  assert.equal(rows[0].state, "実装済");
});

function repo() {
  const root = mkdtempSync(path.join(tmpdir(), "symbols-"));
  mkdirSync(path.join(root, "internal/a"), { recursive: true });
  writeFileSync(path.join(root, "internal/a/u.go"), SRC);
  writeFileSync(
    path.join(root, "internal/a/u_test.go"),
    `package auth\n\nfunc TestExecute(t *testing.T) {\n\tt.Run("二重取り消し", func(t *testing.T) {})\n\ttests := []struct{ name string }{{name: "期限切れ"}}\n\t_ = tests\n}\n`,
  );
  return root;
}

test("宣言とテストがそろっていれば通る", () => {
  const r = checkSymbols({
    planText: ledger(["| L-01 | 「x」 | ③ L1 | `CancelOrderUseCase.Execute` | `internal/a/u.go` | `internal/a/u_test.go` `TestExecute/二重取り消し` `TestExecute/期限切れ` | 実装済 |"]),
    goRoot: repo(),
  });
  assert.deepEqual(r.errors, []);
});

test("宣言の無いシンボル、無いテスト関数、無いサブテストを挙げる", () => {
  const r = checkSymbols({
    planText: ledger(["| L-02 | 「x」 | ③ L1 | `CancelOrderUseCase.Missing` | `internal/a/u.go` | `internal/a/u_test.go` `TestNope` `TestExecute/無い場合` | 実装済 |"]),
    goRoot: repo(),
  });
  assert.equal(r.errors.length, 3);
  assert.ok(r.errors[0].startsWith("L-02"));
});

test("実装ファイルやテストが空、またはファイルが無い行を挙げる", () => {
  const r = checkSymbols({
    planText: ledger([
      "| L-03 | 「x」 | ③ L1 | `X` |  |  | 未着手 |",
      "| L-04 | 「x」 | ③ L1 | — | `internal/a/none.go` | `internal/a/u_test.go` `TestExecute` | 実装済 |",
    ]),
    goRoot: repo(),
  });
  assert.ok(r.errors.some((e) => e.startsWith("L-03") && e.includes("実装")));
  assert.ok(r.errors.some((e) => e.startsWith("L-03") && e.includes("テスト")));
  assert.ok(r.errors.some((e) => e.startsWith("L-04") && e.includes("internal/a/none.go")));
});

test("保留の行は照合せず一覧に出す", () => {
  const r = checkSymbols({ planText: ledger(["| L-05 | 「x」 | ③ L1 | `X` |  |  | 保留（U-01 待ち） |"]), goRoot: repo() });
  assert.deepEqual(r.errors, []);
  assert.deepEqual(r.held, ["L-05 保留（U-01 待ち）"]);
});

test("plan 段階は書式だけを確かめ、ファイルの有無は見ない", () => {
  const r = checkSymbols({
    planText: ledger([
      "| L-06 | 「x」 | ③ L1 | `Y` | `internal/b/new.go` | `internal/b/new_test.go` `TestNew` | 未着手 |",
      "| L-06 | 「x」 | ③ L1 | `Y` | `internal/b/new.go` | `internal/b/new_test.go` `TestNew` | 未着手 |",
      "| L-07 |  | ③ L1 | `Y` | `internal/b/new.go` |  | 未着手 |",
    ]),
    goRoot: repo(),
    stage: "plan",
  });
  assert.ok(r.errors.some((e) => e.includes("L-06") && e.includes("重複")));
  assert.ok(r.errors.some((e) => e.startsWith("L-07") && e.includes("③の記述")));
  assert.ok(r.errors.some((e) => e.startsWith("L-07") && e.includes("テスト")));
  assert.equal(r.errors.length, 3);
});

test("台帳が無ければ parseError を返す", () => {
  assert.match(checkSymbols({ planText: "# 計画\n", goRoot: repo() }).parseError, /要件台帳/);
});
