---
name: spec-design
description: ①Rails現行仕様書から②Go移行・設計仕様書を作り、projects_kanri に保存する。
argument-hint: <機能名>
disable-model-invocation: true
---

# /spec-design — ② Go移行・設計仕様書を作る

引数: `$ARGUMENTS`（機能名）

最初に [共通ルール](../spec-rails/common.md) を読み、その手順に従う。このスキル固有の内容は次のとおり。

1. 作成プロンプトは「Go移行・設計仕様書」のもの。保存先は `go-migration/<機能名>/<機能名>_Go移行・設計仕様書.md`。
2. **前段の①（`<機能名>_Rails現行仕様書.md`）が保存されていることを確認する。** 無ければ停止する。利用者が①の省略をはっきり指示した場合だけ進め、省略したことと、代わりに何を根拠にしたかを文書に書く。
3. ①を `kanri doc show` で読んでから書く。
