package settingo

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"strings"
	"testing"
)

type readmeGoBlock struct {
	heading string
	index   int
	code    string
}

func extractGoBlocksFromReadme(markdown string) []readmeGoBlock {
	var blocks []readmeGoBlock
	currentHeading := ""
	inGoBlock := false
	var currentLines []string
	blockIdx := 0

	for _, line := range strings.Split(markdown, "\n") {
		trimmed := strings.TrimSpace(line)
		if !inGoBlock {
			if strings.HasPrefix(trimmed, "#") {
				currentHeading = strings.TrimSpace(strings.TrimLeft(trimmed, "#"))
				blockIdx = 0
			} else if trimmed == "```go" {
				inGoBlock = true
				currentLines = nil
			}
		} else {
			if trimmed == "```" {
				inGoBlock = false
				blocks = append(blocks, readmeGoBlock{
					heading: currentHeading,
					index:   blockIdx,
					code:    strings.Join(currentLines, "\n"),
				})
				blockIdx++
			} else {
				currentLines = append(currentLines, line)
			}
		}
	}
	return blocks
}

// TestReadmeGoExamples checks every ```go block in README.md directly as written
// (no synthetic wrapping), ensuring every example in README.md is complete, valid,
// copy-pasteable Go code that type-checks against settingo.
func TestReadmeGoExamples(t *testing.T) {
	raw, err := os.ReadFile("../README.md")
	if err != nil {
		t.Fatalf("failed to read README.md: %v", err)
	}

	blocks := extractGoBlocksFromReadme(string(raw))
	if len(blocks) < 6 {
		t.Fatalf("expected at least 6 Go blocks in README.md, found %d", len(blocks))
	}

	for _, blk := range blocks {
		fset := token.NewFileSet()
		file, parseErr := parser.ParseFile(fset, "README.md", blk.code, parser.AllErrors)
		if parseErr != nil {
			t.Fatalf("README.md [%s #%d] failed Go syntax check:\n%v\n--- snippet ---\n%s",
				blk.heading, blk.index, parseErr, blk.code)
		}

		conf := types.Config{
			Importer: importer.ForCompiler(fset, "source", nil),
		}
		if _, typeErr := conf.Check("readme_example", fset, []*ast.File{file}, nil); typeErr != nil {
			t.Errorf("README.md [%s #%d] failed Go type check:\n%v\n--- snippet ---\n%s",
				blk.heading, blk.index, typeErr, blk.code)
		}
	}
}
