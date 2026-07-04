package main

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

var userFacingCalls = map[string]struct{}{
	"NewWindow":                    {},
	"NewMenu":                      {},
	"NewMenuItem":                  {},
	"NewButton":                    {},
	"NewButtonWithIcon":            {},
	"NewCheck":                     {},
	"NewLabel":                     {},
	"NewLabelWithStyle":            {},
	"NewFormItem":                  {},
	"NewSelect":                    {},
	"NewTabItem":                   {},
	"NewTabItemWithIcon":           {},
	"NewCustom":                    {},
	"NewCustomConfirm":             {},
	"ShowConfirm":                  {},
	"SetPlaceHolder":               {},
	"SetText":                      {},
	"NewRichTextFromMarkdown":      {},
	"setStatus":                    {},
	"setOutputStatus":              {},
	"pageHeader":                   {},
	"section":                      {},
	"heading":                      {},
	"muted":                        {},
	"statusBadge":                  {},
	"labeledValue":                 {},
	"runAsync":                     {},
	"runCancelable":                {},
	"runPassphraseAware":           {},
	"runPassphraseAwareCancelable": {},
}

var allowedCategories = map[string]struct{}{
	"backlog":   {},
	"technical": {},
	"userdata":  {},
	"verbatim":  {},
}

type finding struct {
	Path    string
	Line    int
	Literal string
	Call    string
}

func main() {
	root, err := repoRoot()
	if err != nil {
		exitf("%v", err)
	}
	allowlistPath := filepath.Join(root, "scripts", "hardcoded-ui-strings.allowlist")
	allowlist, err := readAllowlist(allowlistPath)
	if err != nil {
		exitf("%v", err)
	}
	findings, err := scanUI(filepath.Join(root, "internal", "ui"), root)
	if err != nil {
		exitf("%v", err)
	}

	seen := make(map[string]struct{})
	unexpectedSeen := make(map[string]struct{})
	var unexpected []finding
	for _, item := range findings {
		key := allowlistKey(item.Path, item.Literal)
		if _, ok := allowlist[key]; ok {
			seen[key] = struct{}{}
			continue
		}
		if _, ok := unexpectedSeen[key]; ok {
			continue
		}
		unexpectedSeen[key] = struct{}{}
		unexpected = append(unexpected, item)
	}

	var unused []string
	for key := range allowlist {
		if _, ok := seen[key]; !ok {
			unused = append(unused, key)
		}
	}
	sort.Strings(unused)

	if len(unexpected) == 0 && len(unused) == 0 {
		return
	}
	if len(unexpected) > 0 {
		fmt.Fprintln(os.Stderr, "Unapproved hard-coded UI strings:")
		for _, item := range unexpected {
			fmt.Fprintf(os.Stderr, "%s:%d: %q in %s\n", item.Path, item.Line, item.Literal, item.Call)
		}
		fmt.Fprintln(os.Stderr)
		fmt.Fprintln(os.Stderr, "Suggested allowlist entries:")
		for _, item := range unexpected {
			fmt.Fprintf(os.Stderr, "%s\t%s\tbacklog\t%s\n", item.Path, strconv.Quote(item.Literal), item.Call)
		}
	}
	if len(unused) > 0 {
		fmt.Fprintln(os.Stderr, "Unused allowlist entries:")
		for _, key := range unused {
			fmt.Fprintln(os.Stderr, key)
		}
	}
	os.Exit(1)
}

func repoRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("go.mod not found from %s", dir)
		}
		dir = parent
	}
}

func readAllowlist(path string) (map[string]struct{}, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	entries := make(map[string]struct{})
	scanner := bufio.NewScanner(file)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := scanner.Text()
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) < 3 {
			return nil, fmt.Errorf("%s:%d: expected path, literal and category columns", path, lineNo)
		}
		literal, err := parseAllowlistLiteral(parts[1])
		if err != nil {
			return nil, fmt.Errorf("%s:%d: invalid literal: %w", path, lineNo, err)
		}
		if _, ok := allowedCategories[parts[2]]; !ok {
			return nil, fmt.Errorf("%s:%d: invalid category %q", path, lineNo, parts[2])
		}
		entries[allowlistKey(parts[0], literal)] = struct{}{}
	}
	return entries, scanner.Err()
}

func parseAllowlistLiteral(value string) (string, error) {
	if strings.HasPrefix(value, `"`) || strings.HasPrefix(value, "`") {
		return strconv.Unquote(value)
	}
	return value, nil
}

func scanUI(dir, root string) ([]finding, error) {
	var findings []finding
	files, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		return nil, err
	}
	for _, file := range files {
		base := filepath.Base(file)
		if strings.HasSuffix(base, "_test.go") || base == "i18n.go" || base == "theme.go" || base == "workflow_state.go" {
			continue
		}
		fileFindings, err := scanFile(file, root)
		if err != nil {
			return nil, err
		}
		findings = append(findings, fileFindings...)
	}
	sort.Slice(findings, func(i, j int) bool {
		if findings[i].Path == findings[j].Path {
			if findings[i].Line == findings[j].Line {
				return findings[i].Literal < findings[j].Literal
			}
			return findings[i].Line < findings[j].Line
		}
		return findings[i].Path < findings[j].Path
	})
	return findings, nil
}

func scanFile(path, root string) ([]finding, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		return nil, err
	}
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return nil, err
	}
	rel = filepath.ToSlash(rel)

	var findings []finding
	ast.Inspect(file, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		name := callName(call.Fun)
		if _, ok := userFacingCalls[name]; !ok {
			return true
		}
		for _, arg := range call.Args {
			for _, literal := range stringLiterals(arg) {
				if shouldIgnoreLiteral(literal) {
					continue
				}
				findings = append(findings, finding{
					Path:    rel,
					Line:    fset.Position(arg.Pos()).Line,
					Literal: literal,
					Call:    name,
				})
			}
		}
		return true
	})
	return findings, nil
}

func callName(expr ast.Expr) string {
	switch typed := expr.(type) {
	case *ast.Ident:
		return typed.Name
	case *ast.SelectorExpr:
		return typed.Sel.Name
	}
	return ""
}

func stringLiterals(expr ast.Expr) []string {
	var values []string
	ast.Inspect(expr, func(node ast.Node) bool {
		literal, ok := node.(*ast.BasicLit)
		if !ok || literal.Kind != token.STRING {
			return true
		}
		value, err := strconv.Unquote(literal.Value)
		if err == nil {
			values = append(values, value)
		}
		return true
	})
	return values
}

func shouldIgnoreLiteral(value string) bool {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return true
	}
	if strings.HasPrefix(trimmed, "http://") || strings.HasPrefix(trimmed, "https://") {
		return true
	}
	return false
}

func allowlistKey(path, literal string) string {
	return path + "\t" + literal
}

func exitf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
