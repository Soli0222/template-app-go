# AGENTS.md

## プロジェクト概要

Go の最小 HTTP アプリ。`GET /healthz` と JSON の `GET /` を提供し、Docker イメージと Helm chart を持つ。

## 設計境界

- 利用手順は [README.md](README.md)、検証の定義は [CI](.github/workflows/ci.yaml) と [Go lint 設定](.golangci.yml) が正本。
- initializer がある場合、生成先のプレースホルダー置換、chart の改名、初期化ファイルの削除を担当する。元テンプレートでは何もしない。生成時も `.github/workflows/` は書き換えず、`init.yaml` のみ削除する。
- リリース対象は GitHub Release、Docker イメージ、Helm chart。公開済みの reusable workflow 参照を変更する場合は、呼び出し契約を確認する。

## 検証

- `go mod tidy -diff`: 依存関係の定義に差分がないことを確認する。
- `golangci-lint config verify`、`golangci-lint fmt --diff`、`golangci-lint run`: v2.16.0 で設定・整形・lint を確認する。整形差分があれば修正する。
- `go test -race -coverprofile=coverage.out ./...` と `go tool cover -func=coverage.out`: race を検査し、カバレッジを出力する。閾値は設けない。
- `go build ./...`、`helm lint --strict charts/__APP_NAME__`、`helm template test charts/__APP_NAME__`、`docker build --tag template-check .`: Go、chart、イメージを検証する。
- initializer がある場合は `python3 .github/template/test_init.py` も実行する。生成先への置換、元テンプレートの非改変、残存 workflow のバイト一致を検証する。

## 外部認証なしのローカル QA

[README のローカル QA 手順](README.md#ローカル-qa)を使う。Go の `httptest` で検証でき、外部サービスの認証や実データは不要。
