// Package routing implements eeRouter's routing strategies and the small,
// safe expression language used by custom routing rules.
package routing

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"eerouter/internal/i18n"
)

// Context is the request snapshot available to routing rules.
type Context struct {
	Tokens          int               `json:"tokens"`
	MaxOutputTokens int               `json:"max_output_tokens"`
	Stream          bool              `json:"stream"`
	HasTools        bool              `json:"has_tools"`
	HasImages       bool              `json:"has_images"`
	MessageCount    int               `json:"message_count"`
	Protocol        string            `json:"protocol"`
	User            string            `json:"user"`
	Model           string            `json:"model"`
	Headers         map[string]string `json:"headers,omitempty"`
}

var contextVars = map[string]bool{
	"tokens": true, "max_output_tokens": true, "stream": true, "has_tools": true,
	"has_images": true, "message_count": true, "protocol": true, "user": true, "model": true,
}

var contextFuncs = map[string]bool{
	"header": true, "contains": true, "startsWith": true, "lower": true, "len": true,
}

// Lexer ---------------------------------------------------------------------

type tokKind int

const (
	tEOF tokKind = iota
	tNumber
	tString
	tIdent
	tLParen
	tRParen
	tComma
	tOp
)

type token struct {
	kind tokKind
	text string
	num  float64
	pos  int
}

func lex(src string) ([]token, error) {
	var out []token
	i := 0
	for i < len(src) {
		c := src[i]
		if c == ' ' || c == '\t' || c == '\n' || c == '\r' {
			i++
			continue
		}
		start := i
		switch {
		case c == '(':
			out = append(out, token{kind: tLParen, text: "(", pos: start})
			i++
		case c == ')':
			out = append(out, token{kind: tRParen, text: ")", pos: start})
			i++
		case c == ',':
			out = append(out, token{kind: tComma, text: ",", pos: start})
			i++
		case c == '"' || c == '\'':
			quote := c
			i++
			var sb strings.Builder
			closed := false
			for i < len(src) {
				ch := src[i]
				if ch == '\\' && i+1 < len(src) {
					next := src[i+1]
					switch next {
					case 'n':
						sb.WriteByte('\n')
					case 't':
						sb.WriteByte('\t')
					default:
						sb.WriteByte(next)
					}
					i += 2
					continue
				}
				if ch == quote {
					i++
					closed = true
					break
				}
				sb.WriteByte(ch)
				i++
			}
			if !closed {
				return nil, i18n.E("expr.unterminatedString", start+1)
			}
			out = append(out, token{kind: tString, text: sb.String(), pos: start})
		case c >= '0' && c <= '9':
			for i < len(src) && ((src[i] >= '0' && src[i] <= '9') || src[i] == '.') {
				i++
			}
			n, err := strconv.ParseFloat(src[start:i], 64)
			if err != nil {
				return nil, i18n.E("expr.invalidNumber", src[start:i])
			}
			out = append(out, token{kind: tNumber, text: src[start:i], num: n, pos: start})
		case c == '=' || c == '!' || c == '<' || c == '>' || c == '&' || c == '|':
			op := string(c)
			if i+1 < len(src) && src[i+1] == '=' {
				op += "="
				i += 2
			} else if (c == '&' && i+1 < len(src) && src[i+1] == '&') || (c == '|' && i+1 < len(src) && src[i+1] == '|') {
				op += string(src[i+1])
				i += 2
			} else {
				i++
			}
			switch op {
			case "==", "!=", "<", "<=", ">", ">=", "&&", "||", "!":
				out = append(out, token{kind: tOp, text: op, pos: start})
			default:
				return nil, i18n.E("expr.unsupportedOperator", start+1, op)
			}
		case isIdentStart(rune(c)):
			for i < len(src) && isIdentPart(rune(src[i])) {
				i++
			}
			out = append(out, token{kind: tIdent, text: src[start:i], pos: start})
		default:
			// Multi-byte rune outside identifiers/strings is rejected with its position.
			r := []rune(src[i:])[0]
			if unicode.IsLetter(r) {
				return nil, i18n.E("expr.nonAsciiIdent", start+1, string(r))
			}
			return nil, i18n.E("expr.unrecognizedChar", start+1, string(r))
		}
	}
	out = append(out, token{kind: tEOF, pos: len(src)})
	return out, nil
}

func isIdentStart(r rune) bool {
	return r == '_' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
}
func isIdentPart(r rune) bool {
	return isIdentStart(r) || (r >= '0' && r <= '9')
}

// Parser / AST --------------------------------------------------------------

type node interface {
	eval(ctx Context) (any, error)
}

type literalNode struct{ val any }

func (n literalNode) eval(Context) (any, error) { return n.val, nil }

type varNode struct{ name string }

func (n varNode) eval(ctx Context) (any, error) {
	switch n.name {
	case "tokens":
		return float64(ctx.Tokens), nil
	case "max_output_tokens":
		return float64(ctx.MaxOutputTokens), nil
	case "stream":
		return ctx.Stream, nil
	case "has_tools":
		return ctx.HasTools, nil
	case "has_images":
		return ctx.HasImages, nil
	case "message_count":
		return float64(ctx.MessageCount), nil
	case "protocol":
		return ctx.Protocol, nil
	case "user":
		return ctx.User, nil
	case "model":
		return ctx.Model, nil
	}
	return nil, i18n.E("expr.unknownVar", n.name)
}

type callNode struct {
	name string
	args []node
}

func (n callNode) eval(ctx Context) (any, error) {
	vals := make([]any, len(n.args))
	for i, a := range n.args {
		v, err := a.eval(ctx)
		if err != nil {
			return nil, err
		}
		vals[i] = v
	}
	switch n.name {
	case "header":
		s, err := wantString(vals, 0)
		if err != nil {
			return nil, err
		}
		return ctx.Headers[strings.ToLower(strings.TrimSpace(s))], nil
	case "contains":
		if len(vals) != 2 {
			return nil, i18n.E("expr.argCount2", "contains")
		}
		a, b, err := wantStrings(vals, 2)
		if err != nil {
			return nil, err
		}
		return strings.Contains(a, b), nil
	case "startsWith":
		if len(vals) != 2 {
			return nil, i18n.E("expr.argCount2", "startsWith")
		}
		a, b, err := wantStrings(vals, 2)
		if err != nil {
			return nil, err
		}
		return strings.HasPrefix(a, b), nil
	case "lower":
		if len(vals) != 1 {
			return nil, i18n.E("expr.argCount1", "lower")
		}
		s, err := wantString(vals, 0)
		if err != nil {
			return nil, err
		}
		return strings.ToLower(s), nil
	case "len":
		if len(vals) != 1 {
			return nil, i18n.E("expr.argCount1", "len")
		}
		s, err := wantString(vals, 0)
		if err != nil {
			return nil, err
		}
		return float64(len([]rune(s))), nil
	}
	return nil, i18n.E("expr.unknownFunc", n.name)
}

type notNode struct{ child node }

func (n notNode) eval(ctx Context) (any, error) {
	v, err := n.child.eval(ctx)
	if err != nil {
		return nil, err
	}
	b, err := wantBool(v)
	if err != nil {
		return nil, err
	}
	return !b, nil
}

type logicNode struct {
	op          string // "and" / "or"
	left, right node
}

func (n logicNode) eval(ctx Context) (any, error) {
	lv, err := n.left.eval(ctx)
	if err != nil {
		return nil, err
	}
	lb, err := wantBool(lv)
	if err != nil {
		return nil, i18n.E("expr.logicBool", n.op, err)
	}
	if n.op == "and" && !lb {
		return false, nil
	}
	if n.op == "or" && lb {
		return true, nil
	}
	rv, err := n.right.eval(ctx)
	if err != nil {
		return nil, err
	}
	rb, err := wantBool(rv)
	if err != nil {
		return nil, i18n.E("expr.logicBool", n.op, err)
	}
	return rb, nil
}

type compareNode struct {
	op          string
	left, right node
}

func (n compareNode) eval(ctx Context) (any, error) {
	lv, err := n.left.eval(ctx)
	if err != nil {
		return nil, err
	}
	rv, err := n.right.eval(ctx)
	if err != nil {
		return nil, err
	}
	return compare(n.op, lv, rv)
}

func compare(op string, l, r any) (bool, error) {
	if op == "contains" || op == "startsWith" {
		ls, lok := l.(string)
		rs, rok := r.(string)
		if !lok || !rok {
			return false, i18n.E("expr.stringCompare", op)
		}
		if op == "contains" {
			return strings.Contains(ls, rs), nil
		}
		return strings.HasPrefix(ls, rs), nil
	}
	// numbers
	ln, lg := toNumber(l)
	rn, rg := toNumber(r)
	if lg && rg {
		switch op {
		case "==":
			return ln == rn, nil
		case "!=":
			return ln != rn, nil
		case ">":
			return ln > rn, nil
		case ">=":
			return ln >= rn, nil
		case "<":
			return ln < rn, nil
		case "<=":
			return ln <= rn, nil
		}
	}
	ls, lsok := l.(string)
	rs, rsok := r.(string)
	if lsok && rsok {
		switch op {
		case "==":
			return ls == rs, nil
		case "!=":
			return ls != rs, nil
		}
		return false, i18n.E("expr.stringOps")
	}
	lb, lbok := l.(bool)
	rb, rbok := r.(bool)
	if lbok && rbok {
		switch op {
		case "==":
			return lb == rb, nil
		case "!=":
			return lb != rb, nil
		}
		return false, i18n.E("expr.boolOps")
	}
	if op == "==" {
		return false, nil
	}
	if op == "!=" {
		return true, nil
	}
	return false, i18n.E("expr.cannotCompare", fmt.Sprintf("%T", l), fmt.Sprintf("%T", r))
}

func toNumber(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case int:
		return float64(x), true
	}
	return 0, false
}

func wantBool(v any) (bool, error) {
	b, ok := v.(bool)
	if !ok {
		return false, i18n.E("expr.needBool", fmt.Sprintf("%T", v))
	}
	return b, nil
}

func wantString(vals []any, idx int) (string, error) {
	if idx >= len(vals) {
		return "", i18n.E("expr.missingStringArg")
	}
	s, ok := vals[idx].(string)
	if !ok {
		return "", i18n.E("expr.argString", idx+1)
	}
	return s, nil
}

func wantStrings(vals []any, n int) (string, string, error) {
	if len(vals) != n {
		return "", "", i18n.E("expr.needStrings", n)
	}
	a, err := wantString(vals, 0)
	if err != nil {
		return "", "", err
	}
	b, err := wantString(vals, 1)
	if err != nil {
		return "", "", err
	}
	return a, b, nil
}

type parser struct {
	toks []token
	pos  int
}

func (p *parser) peek() token { return p.toks[p.pos] }
func (p *parser) next() token {
	t := p.toks[p.pos]
	if p.pos < len(p.toks)-1 {
		p.pos++
	}
	return t
}
func (p *parser) isIdent(word string) bool {
	t := p.peek()
	return t.kind == tIdent && t.text == word
}
func (p *parser) isOp(op string) bool {
	t := p.peek()
	return t.kind == tOp && t.text == op
}

// Expr is a compiled routing rule expression.
type Expr struct {
	Source string
	root   node
}

// Parse compiles a boolean condition expression.
func Parse(src string) (*Expr, error) {
	src = strings.TrimSpace(src)
	if src == "" {
		return nil, i18n.E("expr.empty")
	}
	if len(src) > 1000 {
		return nil, i18n.E("expr.tooLong")
	}
	toks, err := lex(src)
	if err != nil {
		return nil, err
	}
	p := &parser{toks: toks}
	n, err := p.parseOr()
	if err != nil {
		return nil, err
	}
	if p.peek().kind != tEOF {
		t := p.peek()
		return nil, i18n.E("expr.trailing", t.pos+1, t.text)
	}
	return &Expr{Source: src, root: n}, nil
}

// Eval evaluates the expression against a request context. The result must be
// a boolean.
func (e *Expr) Eval(ctx Context) (bool, error) {
	v, err := e.root.eval(ctx)
	if err != nil {
		return false, err
	}
	b, ok := v.(bool)
	if !ok {
		return false, i18n.E("expr.notBoolResult")
	}
	return b, nil
}

func (p *parser) parseOr() (node, error) {
	left, err := p.parseAnd()
	if err != nil {
		return nil, err
	}
	for p.isIdent("or") || p.isOp("||") {
		p.next()
		right, err := p.parseAnd()
		if err != nil {
			return nil, err
		}
		left = logicNode{op: "or", left: left, right: right}
	}
	return left, nil
}

func (p *parser) parseAnd() (node, error) {
	left, err := p.parseNot()
	if err != nil {
		return nil, err
	}
	for p.isIdent("and") || p.isOp("&&") {
		p.next()
		right, err := p.parseNot()
		if err != nil {
			return nil, err
		}
		left = logicNode{op: "and", left: left, right: right}
	}
	return left, nil
}

func (p *parser) parseNot() (node, error) {
	if p.isIdent("not") || p.isOp("!") {
		p.next()
		child, err := p.parseNot()
		if err != nil {
			return nil, err
		}
		return notNode{child: child}, nil
	}
	return p.parseComparison()
}

var compOps = map[string]bool{"==": true, "!=": true, ">": true, ">=": true, "<": true, "<=": true}

func (p *parser) parseComparison() (node, error) {
	left, err := p.parsePrimary()
	if err != nil {
		return nil, err
	}
	t := p.peek()
	op := ""
	switch {
	case t.kind == tOp && compOps[t.text]:
		op = t.text
	case t.kind == tIdent && (t.text == "contains" || t.text == "startsWith"):
		op = t.text
	}
	if op == "" {
		return left, nil
	}
	p.next()
	right, err := p.parsePrimary()
	if err != nil {
		return nil, err
	}
	return compareNode{op: op, left: left, right: right}, nil
}

func (p *parser) parsePrimary() (node, error) {
	t := p.peek()
	switch t.kind {
	case tNumber:
		p.next()
		return literalNode{val: t.num}, nil
	case tString:
		p.next()
		return literalNode{val: t.text}, nil
	case tOp:
		if t.text == "!" || t.text == "&&" || t.text == "||" {
			return nil, i18n.E("expr.operatorPosition", t.pos+1, t.text)
		}
		return nil, i18n.E("expr.operatorMissingOperand", t.pos+1, t.text)
	case tLParen:
		p.next()
		n, err := p.parseOr()
		if err != nil {
			return nil, err
		}
		if p.peek().kind != tRParen {
			return nil, i18n.E("expr.missingRParen")
		}
		p.next()
		return n, nil
	case tIdent:
		p.next()
		switch t.text {
		case "true":
			return literalNode{val: true}, nil
		case "false":
			return literalNode{val: false}, nil
		case "and", "or", "not":
			return nil, i18n.E("expr.keywordPosition", t.pos+1, t.text)
		case "contains", "startsWith":
			if p.peek().kind != tLParen {
				return nil, i18n.E("expr.keywordPosition", t.pos+1, t.text)
			}
		}
		if p.peek().kind == tLParen {
			if !contextFuncs[t.text] {
				return nil, i18n.E("expr.unknownFuncHint", t.text)
			}
			p.next()
			var args []node
			if p.peek().kind != tRParen {
				for {
					a, err := p.parseOr()
					if err != nil {
						return nil, err
					}
					args = append(args, a)
					if p.peek().kind == tComma {
						p.next()
						continue
					}
					break
				}
			}
			if p.peek().kind != tRParen {
				return nil, i18n.E("expr.funcMissingParen", t.text)
			}
			p.next()
			switch t.text {
			case "header", "lower", "len":
				if len(args) != 1 {
					return nil, i18n.E("expr.argCount1", t.text)
				}
			case "contains", "startsWith":
				if len(args) != 2 {
					return nil, i18n.E("expr.argCount2", t.text)
				}
			}
			return callNode{name: t.text, args: args}, nil
		}
		if !contextVars[t.text] {
			return nil, i18n.E("expr.unknownVarHint", t.text)
		}
		return varNode{name: t.text}, nil
	case tEOF:
		return nil, i18n.E("expr.incomplete")
	default:
		return nil, i18n.E("expr.syntax", t.pos+1)
	}
}
