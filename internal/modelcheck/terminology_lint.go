package modelcheck

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"io"
	"strings"
)

// TermFinding is one violation. Line 0 means the finding is about the file as
// a whole (unreadable, symlink, oversize).
type TermFinding struct {
	File    string
	Line    int
	Message string
}

func (f TermFinding) String() string {
	if f.Line == 0 {
		return f.File + ": " + f.Message
	}
	return fmt.Sprintf("%s:%d: %s", f.File, f.Line, f.Message)
}

// termCheck turns the banned rows matched by one name into findings. kind is
// "identifier", "schema name" or "event name".
func termCheck(file string, line int, kind, name string, t *TermTable, cfg *TermConfig) []TermFinding {
	var out []TermFinding
	for _, r := range t.Check(name) {
		if cfg.allowed(file, r) {
			continue
		}
		out = append(out, TermFinding{File: file, Line: line, Message: fmt.Sprintf("%s %q uses %q; use the glossary term %q (%s)", kind, name, r.Key(), r.Term, r.TermPath)})
	}
	return out
}

// LintGo lints the declared identifiers of one Go source file: the package
// name, types, functions and methods, struct and interface fields, parameters,
// results and type parameters, variables, constants, labels, import aliases
// and the names bound by := (including range and type-switch bindings). It
// does not read comments, string literals, struct tags, import paths or any
// use of a name declared elsewhere (a selector such as sarif.Alert is upstream
// vocabulary, not a declaration). It returns the number of identifiers scanned
// (not counting the package name, main, init and the blank identifier) and the
// findings. Unparsable Go is a finding, never a skip.
func LintGo(path string, src []byte, t *TermTable, cfg *TermConfig) (int, []TermFinding) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, src, parser.SkipObjectResolution)
	if err != nil {
		line := 1
		msg := err.Error()
		var list scanner.ErrorList
		if errors.As(err, &list) && len(list) > 0 {
			line, msg = list[0].Pos.Line, list[0].Msg
		}
		return 0, []TermFinding{{File: path, Line: line, Message: "unparsable Go: " + msg}}
	}
	var fs []TermFinding
	n := 0
	decl := func(id *ast.Ident, count bool) {
		if id == nil || id.Name == "_" {
			return
		}
		if count && id.Name != "main" && id.Name != "init" {
			n++
		}
		fs = append(fs, termCheck(path, fset.Position(id.Pos()).Line, "identifier", id.Name, t, cfg)...)
	}
	decl(f.Name, false)
	ast.Inspect(f, func(nd ast.Node) bool {
		switch x := nd.(type) {
		case *ast.FuncDecl:
			decl(x.Name, true)
		case *ast.TypeSpec:
			decl(x.Name, true)
		case *ast.ValueSpec:
			for _, id := range x.Names {
				decl(id, true)
			}
		case *ast.Field:
			for _, id := range x.Names {
				decl(id, true)
			}
		case *ast.AssignStmt:
			if x.Tok == token.DEFINE {
				for _, e := range x.Lhs {
					if id, ok := e.(*ast.Ident); ok {
						decl(id, true)
					}
				}
			}
		case *ast.RangeStmt:
			if x.Tok == token.DEFINE {
				for _, e := range []ast.Expr{x.Key, x.Value} {
					if id, ok := e.(*ast.Ident); ok {
						decl(id, true)
					}
				}
			}
		case *ast.LabeledStmt:
			decl(x.Label, true)
		case *ast.ImportSpec:
			if x.Name != nil && x.Name.Name != "." {
				decl(x.Name, true)
			}
		}
		return true
	})
	return n, fs
}

// ---- contract schemas ---------------------------------------------------------

// schema walk contexts: how the string values and keys of a JSON value are read.
const (
	ctxPlain    = iota // nothing in it is a name
	ctxSchema          // a schema object: its keywords decide
	ctxNameMap         // keys are names (properties, $defs), values are schemas
	ctxRegexMap        // keys are patterns, values are schemas
	ctxNameList        // strings are names (required, enum)
	ctxName            // a string is a name (const, title)
)

// schemaKeywords maps a schema keyword to the context of its value.
var schemaKeywords = map[string]int{
	"properties": ctxNameMap, "$defs": ctxNameMap, "definitions": ctxNameMap, "dependentSchemas": ctxNameMap,
	"patternProperties": ctxRegexMap,
	"required":          ctxNameList, "enum": ctxNameList,
	"const": ctxName, "title": ctxName,
	"items": ctxSchema, "prefixItems": ctxSchema, "allOf": ctxSchema, "anyOf": ctxSchema, "oneOf": ctxSchema,
	"not": ctxSchema, "if": ctxSchema, "then": ctxSchema, "else": ctxSchema, "contains": ctxSchema,
	"additionalProperties": ctxSchema, "unevaluatedProperties": ctxSchema, "unevaluatedItems": ctxSchema, "propertyNames": ctxSchema,
}

type schemaWalk struct {
	dec  *json.Decoder
	src  []byte
	path string
	t    *TermTable
	cfg  *TermConfig
	n    int
	fs   []TermFinding
}

func (w *schemaWalk) lineAt(off int64) int {
	if off > int64(len(w.src)) {
		off = int64(len(w.src))
	}
	return bytes.Count(w.src[:off], []byte("\n")) + 1
}

func (w *schemaWalk) name(s string) {
	w.n++
	w.fs = append(w.fs, termCheck(w.path, w.lineAt(w.dec.InputOffset()), "schema name", s, w.t, w.cfg)...)
}

func (w *schemaWalk) value(ctx int) error {
	tok, err := w.dec.Token()
	if err != nil {
		return err
	}
	switch v := tok.(type) {
	case json.Delim:
		switch v {
		case '{':
			for w.dec.More() {
				kt, err := w.dec.Token()
				if err != nil {
					return err
				}
				key, _ := kt.(string)
				child := ctxPlain
				switch ctx {
				case ctxNameMap:
					w.name(key)
					child = ctxSchema
				case ctxRegexMap:
					child = ctxSchema
				case ctxSchema:
					if c, ok := schemaKeywords[key]; ok {
						child = c
					}
				}
				if err := w.value(child); err != nil {
					return err
				}
			}
			_, err := w.dec.Token() // '}'
			return err
		case '[':
			elem := ctxPlain
			switch ctx {
			case ctxSchema, ctxNameList:
				elem = ctx
			}
			for w.dec.More() {
				if err := w.value(elem); err != nil {
					return err
				}
			}
			_, err := w.dec.Token() // ']'
			return err
		}
	case string:
		if ctx == ctxNameList || ctx == ctxName {
			w.name(v)
		}
	}
	return nil
}

// LintSchema lints the names in one JSON contract schema: property and
// definition names, required entries, enum and const values and the title.
// Prose (description, $comment, examples), $id and $ref are not read. A
// property that is itself called "properties" is a name, not a keyword.
// Malformed JSON is a finding.
func LintSchema(path string, src []byte, t *TermTable, cfg *TermConfig) (int, []TermFinding) {
	w := &schemaWalk{dec: json.NewDecoder(bytes.NewReader(src)), src: src, path: path, t: t, cfg: cfg}
	bad := func(err error) (int, []TermFinding) {
		return w.n, append(w.fs, TermFinding{File: path, Line: w.lineAt(w.dec.InputOffset()), Message: "malformed JSON: " + err.Error()})
	}
	if err := w.value(ctxSchema); err != nil {
		return bad(err)
	}
	if _, err := w.dec.Token(); err != io.EOF {
		return bad(errors.New("trailing data after the JSON value"))
	}
	return w.n, w.fs
}

// LintEvents lints one event-catalogue file: one event name per line (its
// first white-space-separated field); blank lines and lines starting with #
// are ignored and text after the name is a description, not read.
func LintEvents(path string, src []byte, t *TermTable, cfg *TermConfig) (int, []TermFinding) {
	var fs []TermFinding
	n := 0
	for i, l := range strings.Split(strings.ReplaceAll(string(src), "\r\n", "\n"), "\n") {
		f := strings.Fields(l)
		if len(f) == 0 || strings.HasPrefix(f[0], "#") {
			continue
		}
		n++
		fs = append(fs, termCheck(path, i+1, "event name", f[0], t, cfg)...)
	}
	return n, fs
}
