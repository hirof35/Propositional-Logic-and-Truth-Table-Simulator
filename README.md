# 命題論理シミュレーター（Go GUI / 多言語実装）

Go・JavaScript・Swift で実装した命題論理シミュレーターと、Go 標準ライブラリ（net/http）によるブラウザ GUI サーバーのドキュメントです。真理値表の生成、論理式の分類判定（恒真式・充足可能・矛盾）、連言標準形（CNF）への変換を行います。

主な機能
再帰下降パーサー & AST 評価: 括弧と演算子優先順位を考慮した論理式の解析・評価
真理値表の自動生成: 出現する命題変数（英字）を自動抽出し、全 $2^n$ 通りの割り当てを評価
論理式の分類判定:
恒真式（Tautology）: 全行が T
充足可能（Satisfiable / Contingent）: T が 1 行以上存在
矛盾（Contradiction / Unsatisfiable）: 全行が F
連言標準形（CNF）への変換:
-> / <-> の除去
否定正規形（NNF）への変換（二重否定の除去・ド・モルガンの法則）
分配法則による CNF 化
ブラウザ GUI（Go サーバー）: 外部依存なしで http://localhost:8080 に起動し、プリセット選択や JSON API（/api/simulate）経由で結果を表示
対応する構文・演算子
記号	意味	優先順位 / 結合
()	括弧	最優先
!	否定（NOT）	前置・右結合
&	論理積（AND）	左結合
|	論理和（OR）	左結合
->	含意（IMPLIES）	右結合
<->	同値（IFF）	左結合

※ 空白文字は無視されます。命題変数は 1 文字の英字（例: P, Q, R）を想定しています。

セットアップと実行方法
1. Go ブラウザ GUI サーバー（推奨）

main.go として保存し、標準ライブラリのみで実行します。

go run main.go

ブラウザで http://localhost:8080 を開きます。

API エンドポイント
POST /api/simulate
リクエスト例:
{ "formula": "(P -> Q) <-> (!Q -> !P)" }
レスポンス例:
{
Copy path
variables: [
Copy path
0: "P"
Copy path
1: "Q"
Copy path
rows: [
Copy path
0: {
Copy path
P: "T"
Copy path
Q: "T"
Copy path
Result: "T"
Copy path
kind: "恒真式（Tautology）"
Copy path
cnf: "..."
Copy path
2. CLI 版（Go / JavaScript / Swift）
Go: go run sim.go
JavaScript (Node.js): node sim.js
Swift: swift sim.swift
制限事項・注意点
変数数が多くなると真理値表の行数が $2^n$ で増加するため、GUI・CLI ともに実用上は数変数〜十数変数程度を想定しています。
CNF 変換は意味的同値を保ちますが、式によっては節が指数的に展開される場合があります。
構文エラー時はパーサーから位置・文字情報付きのエラーメッセージが返ります。
今後の拡張案
SwiftUI アプリ化: iOS / macOS 向けのネイティブ UI と真理値表ビューの追加
自然演繹（Natural Deduction）: 仮定の導入・除去、含意導入（->I）、含意除去（->E）などの証明ステップ表示・検証
Tseitin 変換 / 節集合表示: 大規模式向けの CNF 変換オプションと DIMACS 出力
