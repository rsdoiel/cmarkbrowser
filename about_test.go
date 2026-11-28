package cmarkbrowser

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// cmarkbrowser DR-0006 item 6: About shows the program's about.md, the page cmt
// makes from codemeta.json. The program embeds it, so it must agree with
// codemeta.json, which is what `make generate` keeps true.
func TestTheEmbeddedAboutPageMatchesCodemeta(t *testing.T) {
	b, err := os.ReadFile("codemeta.json")
	if err != nil {
		t.Fatal(err)
	}
	var cm struct {
		Name        string `json:"name"`
		Version     string `json:"version"`
		Description string `json:"description"`
		Author      []struct {
			Given  string `json:"givenName"`
			Family string `json:"familyName"`
		} `json:"author"`
		CodeRepository string `json:"codeRepository"`
	}
	if err := json.Unmarshal(b, &cm); err != nil {
		t.Fatal(err)
	}
	if AboutText == "" {
		t.Fatal("AboutText is empty: the program does not embed about.md")
	}
	for what, want := range map[string]string{
		"name":        cm.Name,
		"version":     cm.Version,
		"description": strings.TrimSpace(cm.Description),
		"repository":  cm.CodeRepository,
	} {
		if want != "" && !strings.Contains(AboutText, want) {
			t.Errorf("about.md lacks the %s %q: run `make generate`", what, want)
		}
	}
	for _, a := range cm.Author {
		if !strings.Contains(AboutText, a.Family) {
			t.Errorf("about.md lacks the author %s %s", a.Given, a.Family)
		}
	}
	if !strings.Contains(AboutText, "About this software") {
		t.Error("about.md is not cmt's about page")
	}
	if Version != cm.Version {
		t.Errorf("version.go says %s and codemeta.json %s: run `make generate`", Version, cm.Version)
	}
}
