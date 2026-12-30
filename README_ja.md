# ModelHub Server

*[English](README.md) ∙ [日本語](README_ja.md)*

ModelHub Serverは、モデル、データセット、その他のLLM資産を管理するオープンソースプラットフォーム [ModelHub](https://github.com/taylorelley/modelhub) のバックエンドです。機能はREST APIで提供されます。

[OpenCSGs/csghub-server](https://github.com/OpenCSGs/csghub-server) からフォークしました。変更点は [.westernise/REPORT.md](.westernise/REPORT.md)（英語）をご覧ください。

## 主な機能

- ユーザーと組織の作成と管理
- モデルとデータセットの自動タグ付け
- ユーザー、組織、モデル、データの検索
- `.parquet` ファイルなど、データセットファイルのオンラインプレビュー
- 管理者が用意した単語リストによるテキストのチェック
- LFSファイルを含む個々のファイルのダウンロード
- ダウンロード数やいいね数など、モデルとデータセットのアクティビティの追跡

## クイックスタート

> システムリソース要件: 4コアCPU、8GBメモリ、Docker（Compose付き）、`openssl`、`python3`、`ssh-keygen`

```shell
git clone https://github.com/taylorelley/modelhub-server.git
cd modelhub-server
scripts/setup-compose.sh   # ランダムなパスワード、鍵、トークンを含む .env を作成します
docker compose up -d
```

ポータルは <http://localhost:8090>、APIは <http://localhost:8080> で利用できます。APIトークンは128文字以上で、リクエストではBearerトークンとして送信します。詳しい説明は [英語版README](README.md) をご覧ください。

## ライセンス

Apache 2.0ライセンスを使用しています。詳細は [LICENSE](LICENSE) ファイルをご覧ください。

## 貢献

貢献したい場合は、[貢献ガイドライン](docs/en/contributing.md)（英語）に従ってください。

## 謝辞

このプロジェクトは、OpenCSGのCSGHub Serverと、Gin、DuckDB、MinIO、Gitalyなどのオープンソースプロジェクトに基づいています。心から感謝します。
