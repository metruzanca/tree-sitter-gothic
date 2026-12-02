package tree_sitter_gothic_test

import (
	"testing"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_gothic "github.com/vrischmann/tree-sitter-gothic/bindings/go"
)

func TestCanLoadGrammar(t *testing.T) {
	language := tree_sitter.NewLanguage(tree_sitter_gothic.Language())
	if language == nil {
		t.Errorf("Error loading Templ grammar")
	}
}
