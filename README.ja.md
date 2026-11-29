# gopy

[English](README.md) · [한국어](README.ko.md) · [日本語](README.ja.md)

gopy は Python の一部を Go で直接実行する処理系です。Go 1.22 以降が必要です。CPython のインストールは不要です。

## クイックスタート

次のコマンドでリポジトリを取得し、サンプルを実行します。

```sh
git clone https://github.com/hjy0221/gopy.git
cd gopy
go run ./cmd/gopy examples/fibonacci.py
```

サンプルは `print(fibonacci(10))` を呼び出し、`55` を表示します。

## gopython をインストールして実行する

上で取得した gopy フォルダーで、次の順に実行します。

1. 実行ファイルを作ります。1 行目でコマンドを置くフォルダーを作り、2 行目でそこに gopython を保存します。

   ```sh
   mkdir -p "$HOME/.local/bin"
   go build -o "$HOME/.local/bin/gopython" ./cmd/gopy
   ```

   - `mkdir` はディレクトリを作ります。`-p` は不足している親ディレクトリも作り、対象がすでにあればそのまま使います。
   - `go build` は Go のソースから実行ファイルを作ります。`-o` で出力先とファイル名を指定します。`./cmd/gopy` は現在のディレクトリから見た CLI パッケージの場所です。

2. 現在のターミナルで gopython を見つけられるようにします。

   ```sh
   export PATH="$HOME/.local/bin:$PATH"
   ```

3. サンプルを実行します。55 が表示されればインストールは完了です。

   ```sh
   gopython examples/fibonacci.py
   ```

   - `gopython` はインストールした実行ファイルを起動します。`examples/fibonacci.py` は現在のディレクトリから見た、実行する Python ファイルのパスです。

   ```text
   55
   ```

新しいターミナルでも使うには、手順 2 の export 行をシェルの設定ファイルに追加します。zsh では ~/.zshrc に追加してください。「command not found」が表示されたら、そのターミナルで手順 2 をもう一度実行します。

### PATH コマンドの各部分

- `PATH=` シェルがコマンドを探すディレクトリの一覧を設定します。
- `$` `$変数名` の `$` は、その変数の値に置き換えるようシェルに指示する記号です。たとえば `HOME` の値が `/Users/alex` なら、`$HOME/.local/bin` は `/Users/alex/.local/bin` になります。
- `$HOME` ホームディレクトリに展開されます。`$HOME/.local/bin` は手順 1 で `gopython` を置いた場所です。
- `:` 検索するディレクトリ同士を区切ります。
- `$PATH` 変更前の検索一覧に展開されます。既存の場所も引き続き検索できます。
- `export` 変更した変数をシェルから起動するプログラムにも渡します。
- `"..."` ディレクトリ名に空白があっても、展開された値をひとまとまりにします。
- `~/.zshrc` 対話型 zsh の起動時に読み込まれる設定ファイルです。`~` はホームディレクトリを指します。

## 実行オプション

| インストール後 | コマンド (`go run`) | 動作 |
| --- | --- | --- |
| `gopython examples/fibonacci.py` | `go run ./cmd/gopy examples/fibonacci.py` | Python プログラムを実行し、結果を表示します。 |
| `gopython --tokens examples/fibonacci.py` | `go run ./cmd/gopy --tokens examples/fibonacci.py` | 字句解析で得られたトークンを表示します。各行にはトークンの行番号、列番号、種類、元の文字列が表示されます。たとえば `print` は `IDENTIFIER`、`10` は `NUMBER` です。 |
| `gopython --ast examples/fibonacci.py` | `go run ./cmd/gopy --ast examples/fibonacci.py` | 抽象構文木 (AST) を JSON で表示します。式、関数呼び出し、インデントで区切られたブロックの構造を確認できます。 |
| `gopython --help` | `go run ./cmd/gopy --help` | 利用できるオプションを表示して終了します。 |

オプションはファイル名の前に指定します。`--tokens` と `--ast` はどちらか一方を指定してください。どちらもプログラムを実行せずにソースの構造を表示します。

## 標準入力からの実行

ファイル名を省略すると、標準入力から Python ソースを読み込みます。次の例は `7` を表示します。`--tokens` と `--ast` でも標準入力を利用できます。

```sh
printf 'print(1 + 2 * 3)' | go run ./cmd/gopy
```

ここでの `printf` は zsh の組み込みコマンドです。引用符の中の文字列を出力します。パイプ（`|`）がその文字列を gopy に渡し、gopy が Python コードを実行して `7` を表示します。

## 対応する Python の機能

単純な代入、位置引数を取るトップレベルの関数、再帰呼び出し、`return`、`if/else`、`while`、`break`、`continue`、任意精度の十進整数の演算と比較、`print` を実行できます。文字列の出力、`+` による連結、比較、基本的なエスケープ、条件分岐に対応しています。空文字列は偽として扱います。浮動小数点リテラルと連鎖比較は AST で確認できます。浮動小数点、連鎖比較、通常の除算 (`/`)、入れ子の関数の実行にはまだ対応していません。

## 仕組み

字句解析器がソースをトークンに分割し、構文解析器がトークンから AST を作ります。コンパイラが AST をバイトコードに変換し、スタック型 VM が実行します。

- `cmd/gopy/` — CLI と実行オプション
- `internal/lexer/` — 字句解析器
- `internal/parser/ + internal/ast/` — 構文解析器と構文木
- `internal/compiler/ + internal/bytecode/` — コンパイラとバイトコードの定義
- `internal/vm/` — スタック型 VM
- `internal/runtime/` — Python の値の演算と文字列の解釈
- `examples/fibonacci.py` — 55 を表示するサンプル

## その他の実行例

リポジトリのルートで次のコマンドを実行します。ソースから直接実行する場合は、`gopython` を `go run ./cmd/gopy` に置き換えてください。

| 実行コマンド | 内容 | 出力 |
| --- | --- | --- |
| `gopython examples/arithmetic.py` | 整数演算、切り捨て除算、剰余 | `22 12 85`<br>`3 2` |
| `gopython examples/conditionals.py` | if/else で偶数と奇数を判定 | `True False` |
| `gopython examples/functions.py` | 関数から別の関数を呼び出す | `25` |
| `gopython examples/strings.py` | Unicode 文字列、連結、エスケープ、空文字列の条件 | `안녕!`<br>`Hello, gopy!`<br>`line 1`<br>`line 2`<br>`빈 문자열은 거짓` |
| `gopython examples/fibonacci_while.py` | ループでフィボナッチを計算 | `55` |
| `gopython examples/while.py` | 繰り返しのスキップ、中断、通常終了後の else | `1`<br>`3`<br>`4`<br>`done` |

### while ループ

`while` は繰り返すたびに条件を確認します。条件が真ならインデントされた処理を実行し、再び条件を確認します。次の例では `i = i + 1` でカウンターを増やします。

```python
i = 1
while i <= 3:
    print(i)
    i = i + 1
```

`break` は最も内側のループを終了します。`continue` はその回の残りの処理を飛ばし、条件を再確認します。`while ... else` の `else` は、条件が偽になってループが終了すると実行されます。最初から条件が偽の場合も実行され、`break` で終了した場合は実行されません。

ループで計算するフィボナッチの例は `55` を表示します。ループ制御の例は `1`、`3`、`4`、`done` を別々の行に表示します。

### 大きな整数と負数の商・剰余

整数は 64 ビットの範囲を超えて計算できます。たとえば `9223372036854775807` に 1 を加えると `9223372036854775808` になります。次のどちらかのコマンドでサンプルを実行します。

```sh
gopython examples/big_integers.py
# go run
go run ./cmd/gopy examples/big_integers.py
```

出力は次のとおりです。`//` は割り算の結果を負の無限大の方向へ切り下げます。-17 を 5 で割ると -3.4 なので、`-17 // 5` は `-4` です。`%` の剰余が 0 以外の場合、その符号は除数と同じになります。そのため `-17 % 5` は `3` です。結果は `a == (a // b) * b + a % b` を満たします。

```text
9223372036854775808
10000000000000000000000000000000000000000
-4 3
-4 -3
```

0 による除算や剰余演算はエラーになります。十進整数には `100_000` のように数字の間にアンダースコアを入れられます。

## ビルドとテスト

```sh
go build -o gopy ./cmd/gopy
./gopy examples/fibonacci.py
go test ./...
```
