package dodopayments_test

import (
	"errors"
	"fmt"
	"go/ast"
	"go/build"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"regexp"
	"strings"
	"testing"
)

// readmeImports has the packages that the samples in the README can use.
var readmeImports = map[string]string{
	"context":          "context",
	"errors":           "errors",
	"fmt":              "fmt",
	"http":             "net/http",
	"log":              "log",
	"time":             "time",
	"dodopayments":     "github.com/dodopayments/dodopayments-go",
	"option":           "github.com/dodopayments/dodopayments-go/option",
	"workloadidentity": "github.com/dodopayments/dodopayments-go/workloadidentity",
}

// A sample with one of these names is not complete.
var readmePlaceholder = regexp.MustCompile(`Foo|\.\.\.,|\bres\.JSON`)

// TestReadmeSamplesCompile checks the types of the Go samples in the README, and that the names
// of this module in its text exist.
func TestReadmeSamplesCompile(t *testing.T) {
	content, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	readme := string(content)
	build.Default.CgoEnabled = false
	fset := token.NewFileSet()
	source := importer.ForCompiler(fset, "source", nil)

	for _, match := range regexp.MustCompile("(?ms)^```go\n(.*?)^```$").FindAllStringSubmatchIndex(readme, -1) {
		code := readme[match[2]:match[3]]
		name := fmt.Sprintf("README.md:%d", 1+strings.Count(readme[:match[0]], "\n"))
		if readmePlaceholder.MatchString(code) {
			continue
		}
		if strings.HasPrefix(code, "import") {
			code = "package main\n" + code
		} else if !strings.HasPrefix(code, "package") {
			header := "package main\n"
			for pkg, path := range readmeImports {
				if pkg == "dodopayments" || strings.Contains(code, pkg+".") {
					header += fmt.Sprintf("import %s %q\n", pkg, path)
				}
			}
			code = header + "func _(client *dodopayments.Client) {\n{\n" + code + "}\n}\n"
		}
		file, err := parser.ParseFile(fset, name, code, parser.SkipObjectResolution)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		config := types.Config{Importer: source, Error: func(err error) {
			// An unused name is not a problem in a sample.
			var typeErr types.Error
			if !errors.As(err, &typeErr) || !typeErr.Soft {
				t.Errorf("%s: %v\n%s", name, err, code)
			}
		}}
		_, _ = config.Check("main", fset, []*ast.File{file}, nil)
	}

	for _, match := range regexp.MustCompile("`(dodopayments|option|workloadidentity)\\.([A-Z]\\w*)").FindAllStringSubmatch(readme, -1) {
		pkg, err := source.Import(readmeImports[match[1]])
		if err != nil {
			t.Fatal(err)
		}
		if pkg.Scope().Lookup(match[2]) == nil {
			t.Errorf("README.md: %s.%s does not exist", match[1], match[2])
		}
	}
}
