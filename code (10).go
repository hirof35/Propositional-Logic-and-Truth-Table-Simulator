package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"unicode"
)

// AST ノード定義
type Expr interface {
	String() string
	Eval(env map[string]bool) bool
}

type VarExpr struct{ Name string }

func (v *VarExpr) String() string                { return v.Name }
func (v *VarExpr) Eval(env map[string]bool) bool { return env[v.Name] }

type NotExpr struct{ Inner Expr }

func (n *NotExpr) String() string {
	switch n.Inner.(type) {
	case *VarExpr:
		return "!" + n.Inner.String()
	default:
		return "!(" + n.Inner.String() + ")"
	}
}
func (n *NotExpr) Eval(env map[string]bool) bool { return !n.Inner.Eval(env) }

type AndExpr struct{ Left, Right Expr }

func (a *AndExpr) String() string                { return "(" + a.Left.String() + " & " + a.Right.String() + ")" }
func (a *AndExpr) Eval(env map[string]bool) bool { return a.Left.Eval(env) && a.Right.Eval(env) }

type OrExpr struct{ Left, Right Expr }

func (o *OrExpr) String() string                { return "(" + o.Left.String() + " | " + o.Right.String() + ")" }
func (o *OrExpr) Eval(env map[string]bool) bool { return o.Left.Eval(env) || o.Right.Eval(env) }

type ImpliesExpr struct{ Left, Right Expr }

func (i *ImpliesExpr) String() string                { return "(" + i.Left.String() + " -> " + i.Right.String() + ")" }
func (i *ImpliesExpr) Eval(env map[string]bool) bool { return !i.Left.Eval(env) || i.Right.Eval(env) }

type IffExpr struct{ Left, Right Expr }

func (i *IffExpr) String() string                { return "(" + i.Left.String() + " <-> " + i.Right.String() + ")" }
func (i *IffExpr) Eval(env map[string]bool) bool { return i.Left.Eval(env) == i.Right.Eval(env) }

// 再帰下降パーサー
type Parser struct {
	input string
	pos   int
}

func ParseFormula(raw string) (Expr, error) {
	p := &Parser{input: strings.ReplaceAll(raw, " ", ""), pos: 0}
	if p.input == "" {
		return nil, fmt.Errorf("論理式が空です")
	}
	expr, err := p.parseIff()
	if err != nil {
		return nil, err
	}
	if p.pos != len(p.input) {
		return nil, fmt.Errorf("予期しない文字 '%c' が位置 %d にあります", p.input[p.pos], p.pos)
	}
	return expr, nil
}

func (p *Parser) parseIff() (Expr, error) {
	left, err := p.parseImplies()
	if err != nil {
		return nil, err
	}
	for strings.HasPrefix(p.input[p.pos:], "<->") {
		p.pos += 3
		right, err := p.parseImplies()
		if err != nil {
			return nil, err
		}
		left = &IffExpr{Left: left, Right: right}
	}
	return left, nil
}

func (p *Parser) parseImplies() (Expr, error) {
	left, err := p.parseOr()
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(p.input[p.pos:], "->") {
		p.pos += 2
		right, err := p.parseImplies()
		if err != nil {
			return nil, err
		}
		return &ImpliesExpr{Left: left, Right: right}, nil
	}
	return left, nil
}

func (p *Parser) parseOr() (Expr, error) {
	left, err := p.parseAnd()
	if err != nil {
		return nil, err
	}
	for p.pos < len(p.input) && p.input[p.pos] == '|' {
		p.pos++
		right, err := p.parseAnd()
		if err != nil {
			return nil, err
		}
		left = &OrExpr{Left: left, Right: right}
	}
	return left, nil
}

func (p *Parser) parseAnd() (Expr, error) {
	left, err := p.parseNot()
	if err != nil {
		return nil, err
	}
	for p.pos < len(p.input) && p.input[p.pos] == '&' {
		p.pos++
		right, err := p.parseNot()
		if err != nil {
			return nil, err
		}
		left = &AndExpr{Left: left, Right: right}
	}
	return left, nil
}

func (p *Parser) parseNot() (Expr, error) {
	if p.pos < len(p.input) && p.input[p.pos] == '!' {
		p.pos++
		inner, err := p.parseNot()
		if err != nil {
			return nil, err
		}
		return &NotExpr{Inner: inner}, nil
	}
	return p.parsePrimary()
}

func (p *Parser) parsePrimary() (Expr, error) {
	if p.pos >= len(p.input) {
		return nil, fmt.Errorf("式が途中で終わっています")
	}
	if p.input[p.pos] == '(' {
		p.pos++
		inner, err := p.parseIff()
		if err != nil {
			return nil, err
		}
		if p.pos >= len(p.input) || p.input[p.pos] != ')' {
			return nil, fmt.Errorf("閉じ括弧 ')' が見つかりません")
		}
		p.pos++
		return inner, nil
	}
	if unicode.IsLetter(rune(p.input[p.pos])) {
		name := string(p.input[p.pos])
		p.pos++
		return &VarExpr{Name: name}, nil
	}
	return nil, fmt.Errorf("無効なトークン '%c'", p.input[p.pos])
}

// 1. -> と <-> の除去
func eliminateArrows(e Expr) Expr {
	switch n := e.(type) {
	case *VarExpr:
		return n
	case *NotExpr:
		return &NotExpr{Inner: eliminateArrows(n.Inner)}
	case *AndExpr:
		return &AndExpr{Left: eliminateArrows(n.Left), Right: eliminateArrows(n.Right)}
	case *OrExpr:
		return &OrExpr{Left: eliminateArrows(n.Left), Right: eliminateArrows(n.Right)}
	case *ImpliesExpr:
		a := eliminateArrows(n.Left)
		b := eliminateArrows(n.Right)
		return &OrExpr{Left: &NotExpr{Inner: a}, Right: b}
	case *IffExpr:
		a := eliminateArrows(n.Left)
		b := eliminateArrows(n.Right)
		leftImp := &OrExpr{Left: &NotExpr{Inner: a}, Right: b}
		rightImp := &OrExpr{Left: &NotExpr{Inner: b}, Right: a}
		return &AndExpr{Left: leftImp, Right: rightImp}
	default:
		return e
	}
}

// 2. 否定正規形（NNF）へ変換
func toNNF(e Expr) Expr {
	switch n := e.(type) {
	case *VarExpr:
		return n
	case *AndExpr:
		return &AndExpr{Left: toNNF(n.Left), Right: toNNF(n.Right)}
	case *OrExpr:
		return &OrExpr{Left: toNNF(n.Left), Right: toNNF(n.Right)}
	case *NotExpr:
		switch inner := n.Inner.(type) {
		case *VarExpr:
			return n
		case *NotExpr:
			return toNNF(inner.Inner) // !!A -> A
		case *AndExpr:
			// !(A & B) -> !A | !B
			return &OrExpr{Left: toNNF(&NotExpr{Inner: inner.Left}), Right: toNNF(&NotExpr{Inner: inner.Right})}
		case *OrExpr:
			// !(A | B) -> !A & !B
			return &AndExpr{Left: toNNF(&NotExpr{Inner: inner.Left}), Right: toNNF(&NotExpr{Inner: inner.Right})}
		}
	}
	return e
}

// 3. 分配法則を適用して CNF へ変換
func distributeOrOverAnd(e Expr) Expr {
	switch n := e.(type) {
	case *AndExpr:
		return &AndExpr{Left: distributeOrOverAnd(n.Left), Right: distributeOrOverAnd(n.Right)}
	case *OrExpr:
		left := distributeOrOverAnd(n.Left)
		right := distributeOrOverAnd(n.Right)
		if andL, ok := left.(*AndExpr); ok {
			// (X & Y) | Z -> (X | Z) & (Y | Z)
			return &AndExpr{
				Left:  distributeOrOverAnd(&OrExpr{Left: andL.Left, Right: right}),
				Right: distributeOrOverAnd(&OrExpr{Left: andL.Right, Right: right}),
			}
		}
		if andR, ok := right.(*AndExpr); ok {
			// X | (Y & Z) -> (X | Y) & (X | Z)
			return &AndExpr{
				Left:  distributeOrOverAnd(&OrExpr{Left: left, Right: andR.Left}),
				Right: distributeOrOverAnd(&OrExpr{Left: left, Right: andR.Right}),
			}
		}
		return &OrExpr{Left: left, Right: right}
	default:
		return e
	}
}

func collectVars(e Expr, set map[string]bool) {
	switch n := e.(type) {
	case *VarExpr:
		set[n.Name] = true
	case *NotExpr:
		collectVars(n.Inner, set)
	case *AndExpr:
		collectVars(n.Left, set)
		collectVars(n.Right, set)
	case *OrExpr:
		collectVars(n.Left, set)
		collectVars(n.Right, set)
	case *ImpliesExpr:
		collectVars(n.Left, set)
		collectVars(n.Right, set)
	case *IffExpr:
		collectVars(n.Left, set)
		collectVars(n.Right, set)
	}
}

type SimResponse struct {
	Variables []string            `json:"variables"`
	Rows      []map[string]string `json:"rows"`
	Kind      string              `json:"kind"`
	CNF       string              `json:"cnf"`
	Error     string              `json:"error,omitempty"`
}

func evaluateAll(raw string) SimResponse {
	expr, err := ParseFormula(raw)
	if err != nil {
		return SimResponse{Error: err.Error()}
	}

	varSet := make(map[string]bool)
	collectVars(expr, varSet)
	vars := make([]string, 0, len(varSet))
	for v := range varSet {
		vars = append(vars, v)
	}
	sort.Strings(vars)

	n := len(vars)
	trueCount := 0
	rows := make([]map[string]string, 0, 1<<n)

	for i := 0; i < (1 << n); i++ {
		env := make(map[string]bool)
		row := make(map[string]string)
		for j, v := range vars {
			val := ((i >> (n - 1 - j)) & 1) == 1
			env[v] = val
			if val {
				row[v] = "T"
			} else {
				row[v] = "F"
			}
		}
		res := expr.Eval(env)
		if res {
			trueCount++
			row["Result"] = "T"
		} else {
			row["Result"] = "F"
		}
		rows = append(rows, row)
	}

	totalRows := 1 << n
	kind := "充足可能（Contingent / Satisfiable）"
	if trueCount == totalRows {
		kind = "恒真式（Tautology）"
	} else if trueCount == 0 {
		kind = "矛盾（Contradiction / Unsatisfiable）"
	}

	cnfExpr := distributeOrOverAnd(toNNF(eliminateArrows(expr)))

	return SimResponse{
		Variables: vars,
		Rows:      rows,
		Kind:      kind,
		CNF:       cnfExpr.String(),
	}
}

const indexHTML = `<!DOCTYPE html>
<html lang="ja">
<head>
<meta charset="UTF-8">
<title>命題シミュレーター (Go GUI)</title>
<style>
  body { font-family: system-ui, sans-serif; max-width: 780px; margin: 2rem auto; padding: 0 1rem; background: #f8fafc; color: #0f172a; }
  .card { background: #fff; border: 1px solid #e2e8f0; border-radius: 10px; padding: 1.25rem; margin-bottom: 1rem; box-shadow: 0 1px 2px rgba(0,0,0,.04); }
  .row { display: flex; gap: 0.5rem; }
  input { flex: 1; padding: 0.6rem 0.8rem; font-size: 1rem; border: 1px solid #cbd5e1; border-radius: 6px; font-family: ui-monospace, monospace; }
  button { padding: 0.6rem 1.1rem; font-size: 0.95rem; background: #2563eb; color: #fff; border: none; border-radius: 6px; cursor: pointer; }
  button:hover { background: #1d4ed8; }
  .presets { display: flex; flex-wrap: wrap; gap: 0.4rem; margin-top: 0.6rem; }
  .preset { background: #e2e8f0; color: #1e293b; font-size: 0.8rem; padding: 0.3rem 0.6rem; }
  .preset:hover { background: #cbd5e1; }
  table { width: 100%; border-collapse: collapse; margin-top: 0.5rem; font-family: ui-monospace, monospace; }
  th, td { border: 1px solid #e2e8f0; padding: 0.45rem 0.6rem; text-align: center; }
  th { background: #f1f5f9; }
  .t { color: #15803d; font-weight: 700; }
  .f { color: #b91c1c; font-weight: 700; }
  .err { color: #b91c1c; font-weight: 600; }
  .badge { display: inline-block; padding: 0.25rem 0.6rem; border-radius: 999px; background: #eff6ff; color: #1d4ed8; font-weight: 600; font-size: 0.9rem; }
  code { background: #f1f5f9; padding: 0.2rem 0.4rem; border-radius: 4px; }
</style>
</head>
<body>
  <h1>命題論理シミュレーター</h1>
  <div class="card">
    <div class="row">
      <input id="formula" value="(P -> Q) <-> (!Q -> !P)" placeholder="例: !(P & Q) <-> (!P | !Q)">
      <button onclick="runSim()">評価する</button>
    </div>
    <div class="presets">
      <button class="preset" onclick="setFormula('(P -> Q) <-> (!Q -> !P)')">対偶（恒真式）</button>
      <button class="preset" onclick="setFormula('!(P & Q) <-> (!P | !Q)')">ド・モルガン</button>
      <button class="preset" onclick="setFormula('P & !P')">矛盾</button>
      <button class="preset" onclick="setFormula('(P | Q) & R')">CNF分配例</button>
    </div>
    <p style="font-size:0.85rem;color:#475569;margin-bottom:0;">演算子: <code>!</code> (NOT), <code>&amp;</code> (AND), <code>|</code> (OR), <code>-&gt;</code> (含意), <code>&lt;-&gt;</code> (同値), <code>()</code></p>
  </div>
  <div id="output" class="card" style="display:none;"></div>

<script>
function setFormula(f) {
  document.getElementById('formula').value = f;
  runSim();
}

async function runSim() {
  const formula = document.getElementById('formula').value;
  const res = await fetch('/api/simulate', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ formula })
  });
  const data = await res.json();
  const out = document.getElementById('output');
  out.style.display = 'block';

  if (data.error) {
    out.innerHTML = '<div class="err">エラー: ' + data.error + '</div>';
    return;
  }

  let html = '<div style="margin-bottom:0.75rem;"><span class="badge">' + data.kind + '</span></div>';
  html += '<div style="margin-bottom:1rem;"><strong>連言標準形（CNF）:</strong> <code>' + data.cnf + '</code></div>';

  html += '<table><thead><tr>';
  for (const v of data.variables) html += '<th>' + v + '</th>';
  html += '<th>Result</th></tr></thead><tbody>';

  for (const row of data.rows) {
    html += '<tr>';
    for (const v of data.variables) {
      const cls = row[v] === 'T' ? 't' : 'f';
      html += '<td class="' + cls + '">' + row[v] + '</td>';
    }
    const rCls = row.Result === 'T' ? 't' : 'f';
    html += '<td class="' + rCls + '">' + row.Result + '</td></tr>';
  }
  html += '</tbody></table>';
  out.innerHTML = html;
}

runSim();
</script>
</body>
</html>`

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, indexHTML)
	})

	http.HandleFunc("/api/simulate", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			Formula string `json:"formula"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		resp := evaluateAll(req.Formula)
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		json.NewEncoder(w).Encode(resp)
	})

	addr := ":8080"
	fmt.Printf("サーバー起動中: http://localhost%s\n", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		fmt.Println("起動エラー:", err)
	}
}
