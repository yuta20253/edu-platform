# edu-platform

## Go API の起動に必要な環境変数

`go` サービスは、次の値をリポジトリルートの `.env` から読みます。`.env` は Git の管理対象外です。秘密の値はコミットしないでください。

| 変数 | 内容 | 値の場所（開発環境） |
|-|-|-|
| `SECRET_KEY_BASE` | パスワードリセットトークン用の鍵。Rails が実際に使う値と同じにする | `rails/tmp/local_secret.txt`（Rails を一度起動すると作られる） |
| `DEVISE_JWT_SECRET_KEY` | JWT の署名鍵。Rails と同じ値にする | `rails/.env` |
| `FRONTEND_URL` | メールのリンクの基点になるフロントエンドの URL | `rails/.env` |

`SECRET_KEY_BASE` か `DEVISE_JWT_SECRET_KEY` が空の場合、`go` サービスは起動しません。

リポジトリのルートで次を実行すると、値を画面に表示せずに `.env` を作れます（既存の `.env` は上書きされます）。

```sh
{
  echo "SECRET_KEY_BASE=$(cat rails/tmp/local_secret.txt)"
  grep -E '^(DEVISE_JWT_SECRET_KEY|FRONTEND_URL)=' rails/.env
} > .env
docker compose up -d go
```
