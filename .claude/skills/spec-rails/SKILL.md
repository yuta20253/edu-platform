---
name: spec-rails
description: Go 移行の①Rails現行仕様書を、main の Rails のコードを読んで作り、projects_kanri に保存する。
argument-hint: <機能名>
disable-model-invocation: true
---

# /spec-rails — ① Rails現行仕様書を作る

引数: `$ARGUMENTS`（機能名。例 `認証機能`）

最初に [common.md](common.md) を読み、その手順に従う。このスキル固有の内容は次のとおり。

1. 作成プロンプトは「Rails現行仕様書」のもの。保存先は `go-migration/<機能名>/<機能名>_Rails現行仕様書.md`。
2. **Rails のコードは作業ツリーではなく `origin/main` から読む**（今いるブランチに左右されないようにするため）。
   - 最初に `git fetch origin main`。失敗したら停止する。
   - ファイル一覧: `git ls-tree -r --name-only origin/main -- rails/`
   - 検索: `git grep -n <語> origin/main -- rails/`
   - 内容: `git show origin/main:rails/<パス>`
3. 読んだファイルに無いことは書かない。確かめられない点は、推測せず利用者に示す。
4. 全体機能一覧（`Rails現行機能一覧.md`）は、利用者に頼まれたときだけ作る。
5. 文書に、調べた `origin/main` のコミット（`git rev-parse origin/main`）を書く。
