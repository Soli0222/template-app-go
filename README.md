# __APP_NAME__

`__REPOSITORY__` の Go HTTP アプリ。`GET /healthz` と JSON の `GET /` を提供する。

リポジトリ名は英数字とハイフンで63文字以内にする（先頭・末尾は英数字）。chart名との衝突を防ぐため、ドットやアンダースコアからの自動変換は行わない。

## 作成後

1. `Initialize repository` が成功し、module path・image名・chart名と初期化 workflow の削除を確認する。起動しなければ Actions から手動実行する。
2. `gh repo edit __REPOSITORY__ --add-topic repo-baseline` で集中管理に参加する。テンプレートそのものには topic を付けない。
3. [ローカル QA](#ローカル-qa)と CI の成功を確認する。

Conventional Commits から repo-baseline が日次で release PR を作り、CI 成功後に週次マージする。App 鍵の登録は不要。Release → amd64/arm64 image → Helm chart は同じ run の GITHUB_TOKEN で公開する。失敗時は `Retry Release Publish` を使う。

image は `ghcr.io/__IMAGE_NAME__`、chart は `oci://ghcr.io/__OCI_OWNER__/charts/__APP_NAME__`。GHCR の初回公開後は image と chart の package visibility / repository access を確認する。公開リポジトリでも GHCR package は自動で public になるとは限らない。

```sh
helm lint --strict charts/__APP_NAME__
helm template test charts/__APP_NAME__
```

## ローカル QA

リポジトリのルートで実行する。`go.mod` に指定した Go を使う。GitHub 認証、外部サービス、環境変数は不要。

```sh
go test ./...
```

`httptest` で `/healthz` と `/` が成功し、未定義のパスが 404 になることを確認する。サーバーを起動しないため、停止操作は不要。

テンプレートまたは初期化前のリポジトリでは、Python 3 と Git を使って initializer も検証できる。

```sh
python3 .github/template/test_init.py
```

テストは一時ディレクトリだけで展開し、成功時に `OK` を表示する。生成先では初期化後にこのテストファイルは削除される。

[Lefthook](https://lefthook.dev/installation/) を使う場合は、インストール後に `lefthook install` を一度実行する。コミット前のテストは `lefthook run pre-commit` でも実行できる。

サーバーを手動で確認する場合は `go run .` で起動し、`Ctrl+C` で停止する。`PORT`（既定 8080）は任意。サーバーは全インターフェースで待ち受けるため、通常のローカル QA には `go test ./...` を使う。
