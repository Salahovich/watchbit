package lang

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const (
	open  = "\u2068"
	close = "\u2069"
)

func TestSay(t *testing.T) {
	for text, want := range map[string]string{
		"It has already ended.":             "انتهى بالفعل.",
		"Node.js uses more and more memory": "يستهلك " + open + "Node.js" + close + " ذاكرة أكثر فأكثر",
		// A part of Windows has a name of its own in both languages.
		"More and more memory goes to Windows Search":  "يستهلك " + open + "بحث Windows" + close + " ذاكرة أكثر فأكثر",
		"Only 7.5 GB are left. Free some space on it.": "لم يبقَ سوى " + open + "7.5 GB" + close + ". أفرغ بعض المساحة عليه.",
		"It starts again on January 5.":                "تتجدد يوم " + open + open + "5" + close + " يناير" + close + ".",
		// The name of an app can look like the end of a sentence.
		"Mr. Robot uses more and more memory": "يستهلك " + open + "Mr. Robot" + close + " ذاكرة أكثر فأكثر",
		"Something from Windows":              "Something from Windows",
		"":                                    "",
	} {
		if got := Say("ar", text); got != want {
			t.Errorf("%q became %q, want %q", text, got, want)
		}
		if got := Say("en", text); got != text {
			t.Errorf("%q changed in English: %q", text, got)
		}
	}
	if got := Say("ar", "a.zip\nQuit"); got != "a.zip\nإنهاء" {
		t.Errorf("two lines became %q", got)
	}
}

// Logs and developers read English, so what is only for them needs no translation.
var forOthers = []string{"structure/", "timeline/", "store/"}

var (
	sentence = regexp.MustCompile(`^[A-Z\x00].* .*[a-z)\x00][.?!:]( \x00)?$`)
	english  = regexp.MustCompile(`\b(the|is|are|to|of|you|your|this|it|not|and|again)\b`)
	verb     = regexp.MustCompile(`%(\.\d)?[a-z]`)
)

// textOf puts a sign in the place of each value.
func textOf(e ast.Expr) (string, bool) {
	switch e := e.(type) {
	case *ast.BasicLit:
		if e.Kind == token.STRING {
			text, err := strconv.Unquote(e.Value)
			return strings.ReplaceAll(verb.ReplaceAllString(text, "\x00"), "%%", "%"), err == nil
		}
	case *ast.BinaryExpr:
		left, first := textOf(e.X)
		right, second := textOf(e.Y)
		return left + right, e.Op == token.ADD && (first || second)
	}
	return "\x00", false
}

func TestEverySentenceHasAnArabicOne(t *testing.T) {
	found := 0
	err := filepath.WalkDir("..", func(name string, _ fs.DirEntry, err error) error {
		name = strings.TrimPrefix(filepath.ToSlash(name), "../")
		if err != nil || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") ||
			slices.ContainsFunc(forOthers, func(other string) bool { return strings.HasPrefix(name, other) }) {
			return err
		}
		files := token.NewFileSet()
		file, err := parser.ParseFile(files, filepath.Join("..", name), nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		ast.Inspect(file, func(node ast.Node) bool {
			e, ok := node.(ast.Expr)
			if !ok {
				return true
			}
			text, ok := textOf(e)
			if !ok {
				return true
			}
			if text = strings.TrimSpace(text); sentence.MatchString(text) {
				found++
				if said := Say("ar", strings.ReplaceAll(text, "\x00", "7")); english.MatchString(said) || said == strings.ReplaceAll(text, "\x00", "7") {
					t.Errorf("%s:%d: no translation in ar/engine.json for %q, only %q", name, files.Position(e.Pos()).Line, text, said)
				}
			}
			return false
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if found < 80 {
		t.Errorf("only %d sentences were found", found)
	}
}
