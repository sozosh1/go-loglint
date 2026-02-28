package loglint

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

var Analyzer = NewAnalyzer(DefaultSettings())

func NewAnalyzer(settings Settings) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name:     "loglint",
		Doc:      "checks log messages for formatting and sensitive data rules",
		Requires: []*analysis.Analyzer{inspect.Analyzer},
		Run: func(pass *analysis.Pass) (any, error) {
			return run(pass, settings)
		},
	}
}

func run(pass *analysis.Pass, settings Settings) (any, error) {
	ins, _ := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	if ins == nil {
		return nil, nil
	}

	nodeFilter := []ast.Node{(*ast.CallExpr)(nil)}
	ins.Preorder(nodeFilter, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		msgExpr, ok := extractMessageExpr(pass, call)
		if !ok {
			return
		}

		msg, msgLiteral, lit := constString(pass, msgExpr)
		parts, idents := collectStringParts(pass, msgExpr)

		if settings.CheckLowercase && msgLiteral && msg != "" {
			checkLowercase(pass, msgExpr, msg, lit)
		}
		if settings.CheckEnglish && msgLiteral && msg != "" {
			checkEnglish(pass, msgExpr, msg, lit)
		}
		sensitiveHit := false
		if settings.CheckSensitive {
			sensitiveHit = checkSensitive(pass, msgExpr, msg, parts, idents, settings)
		}
		if settings.CheckSymbols && msgLiteral && msg != "" && !sensitiveHit {
			checkSymbols(pass, msgExpr, msg, lit)
		}
	})

	return nil, nil
}

func extractMessageExpr(pass *analysis.Pass, call *ast.CallExpr) (ast.Expr, bool) {
	if len(call.Args) == 0 {
		return nil, false
	}

	fun, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return nil, false
	}

	name := fun.Sel.Name
	if !isLogMethod(name) {
		return nil, false
	}

	if isSlogSelector(pass, fun.X) || isZapSelector(pass, fun.X) {
		return call.Args[0], true
	}

	return nil, false
}

func isLogMethod(name string) bool {
	switch name {
	case "Info", "Error", "Warn", "Debug":
		return true
	default:
		return false
	}
}

func isSlogSelector(pass *analysis.Pass, expr ast.Expr) bool {
	if ident, ok := expr.(*ast.Ident); ok && ident.Name == "slog" {
		return true
	}

	typ := pass.TypesInfo.TypeOf(expr)
	return isNamedType(typ, "log/slog", "Logger")
}

func isZapSelector(pass *analysis.Pass, expr ast.Expr) bool {
	typ := pass.TypesInfo.TypeOf(expr)
	return isNamedType(typ, "go.uber.org/zap", "Logger")
}

func isNamedType(t types.Type, pkgPath, typeName string) bool {
	if t == nil {
		return false
	}
	if ptr, ok := t.(*types.Pointer); ok {
		t = ptr.Elem()
	}
	named, ok := t.(*types.Named)
	if !ok {
		return false
	}
	obj := named.Obj()
	if obj == nil || obj.Pkg() == nil {
		return false
	}
	return obj.Pkg().Path() == pkgPath && obj.Name() == typeName
}

func constString(pass *analysis.Pass, expr ast.Expr) (string, bool, *ast.BasicLit) {
	if lit, ok := expr.(*ast.BasicLit); ok && lit.Kind == token.STRING {
		s, err := strconv.Unquote(lit.Value)
		if err == nil {
			return s, true, lit
		}
	}

	if tv, ok := pass.TypesInfo.Types[expr]; ok && tv.Value != nil {
		if tv.Value.Kind() == constant.String {
			return constant.StringVal(tv.Value), true, nil
		}
	}

	return "", false, nil
}

func collectStringParts(pass *analysis.Pass, expr ast.Expr) ([]string, []string) {
	var parts []string
	var idents []string

	var walk func(ast.Expr)
	walk = func(e ast.Expr) {
		switch v := e.(type) {
		case *ast.BasicLit:
			if v.Kind == token.STRING {
				if s, err := strconv.Unquote(v.Value); err == nil {
					parts = append(parts, s)
				}
			}
		case *ast.BinaryExpr:
			if v.Op == token.ADD {
				walk(v.X)
				walk(v.Y)
			}
		case *ast.Ident:
			idents = append(idents, v.Name)
		default:
			if tv, ok := pass.TypesInfo.Types[e]; ok && tv.Value != nil && tv.Value.Kind() == constant.String {
				parts = append(parts, constant.StringVal(tv.Value))
			}
		}
	}

	walk(expr)
	return parts, idents
}

func diagRange(msgExpr ast.Expr, lit *ast.BasicLit) (token.Pos, token.Pos) {
	if lit != nil {
		return lit.Pos(), lit.End()
	}
	return msgExpr.Pos(), msgExpr.End()
}

func checkLowercase(pass *analysis.Pass, msgExpr ast.Expr, msg string, lit *ast.BasicLit) {
	runes := []rune(msg)
	if len(runes) == 0 {
		return
	}
	if unicode.IsUpper(runes[0]) {
		pos, end := diagRange(msgExpr, lit)
		diag := analysis.Diagnostic{
			Pos:     pos,
			End:     end,
			Message: "log message should start with a lowercase letter",
		}
		if lit != nil {
			newRunes := append([]rune{}, runes...)
			newRunes[0] = unicode.ToLower(newRunes[0])
			fixed := strconv.Quote(string(newRunes))
			diag.SuggestedFixes = []analysis.SuggestedFix{
				{
					Message: "make first letter lowercase",
					TextEdits: []analysis.TextEdit{
						{
							Pos:     lit.Pos(),
							End:     lit.End(),
							NewText: []byte(fixed),
						},
					},
				},
			}
		}
		pass.Report(diag)
	}
}

func checkEnglish(pass *analysis.Pass, msgExpr ast.Expr, msg string, lit *ast.BasicLit) {
	for _, r := range msg {
		if unicode.IsLetter(r) && !unicode.In(r, unicode.Latin) {
			pos, end := diagRange(msgExpr, lit)
			pass.Report(analysis.Diagnostic{
				Pos:     pos,
				End:     end,
				Message: "log message should contain only English letters",
			})
			return
		}
	}
}

func checkSymbols(pass *analysis.Pass, msgExpr ast.Expr, msg string, lit *ast.BasicLit) {
	for _, r := range msg {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == ' ' {
			continue
		}
		pos, end := diagRange(msgExpr, lit)
		pass.Report(analysis.Diagnostic{
			Pos:     pos,
			End:     end,
			Message: "log message should not contain special symbols or emoji",
		})
		return
	}
}

func checkSensitive(pass *analysis.Pass, msgExpr ast.Expr, msg string, parts, idents []string, settings Settings) bool {
	patterns := settings.SensitivePatterns
	if len(patterns) == 0 {
		patterns = DefaultSensitivePatterns
	}

	if msg != "" && containsSensitiveLiteral(msg, patterns) {
		pass.Report(analysis.Diagnostic{
			Pos:     msgExpr.Pos(),
			End:     msgExpr.End(),
			Message: "log message may contain sensitive data",
		})
		return true
	}

	for _, part := range parts {
		if containsSensitiveLiteral(part, patterns) {
			pass.Report(analysis.Diagnostic{
				Pos:     msgExpr.Pos(),
				End:     msgExpr.End(),
				Message: "log message may contain sensitive data",
			})
			return true
		}
	}

	for _, ident := range idents {
		if containsSensitive(ident, patterns) {
			pass.Report(analysis.Diagnostic{
				Pos:     msgExpr.Pos(),
				End:     msgExpr.End(),
				Message: "log message may contain sensitive data",
			})
			return true
		}
	}
	return false
}

func containsSensitiveLiteral(s string, patterns []string) bool {
	if !containsSensitive(s, patterns) {
		return false
	}
	return strings.ContainsAny(s, ":=")
}

func containsSensitive(s string, patterns []string) bool {
	lower := strings.ToLower(s)
	for _, p := range patterns {
		if p == "" {
			continue
		}
		if strings.Contains(lower, strings.ToLower(p)) {
			return true
		}
	}
	return false
}
