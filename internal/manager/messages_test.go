package manager

import (
	"encoding/xml"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strconv"
	"strings"
	"testing"
)

type resxFile struct {
	Data []struct {
		Name  string `xml:"name,attr"`
		Value string `xml:"value"`
	} `xml:"data"`
}

// Every fixed message in messages.go must have a Manager* key in the desktop
// neutral resources with exactly the same text, so the desktop UI can map the
// manager's English text to its localized resources.
func TestManagerMessagesHaveDesktopResources(t *testing.T) {
	raw, err := os.ReadFile("../../desktop/UsbRelay/Strings.resx")
	if err != nil {
		t.Fatal(err)
	}
	var resources resxFile
	if err := xml.Unmarshal(raw, &resources); err != nil {
		t.Fatal(err)
	}
	managerTexts := map[string]bool{}
	for _, entry := range resources.Data {
		if strings.HasPrefix(entry.Name, "Manager") {
			managerTexts[entry.Value] = true
		}
	}
	// Read the constants from messages.go itself, so a new message cannot skip this check.
	file, err := parser.ParseFile(token.NewFileSet(), "messages.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	constants := map[string]string{}
	for _, declaration := range file.Decls {
		group, ok := declaration.(*ast.GenDecl)
		if !ok || group.Tok != token.CONST {
			continue
		}
		for _, spec := range group.Specs {
			value := spec.(*ast.ValueSpec)
			for i, name := range value.Names {
				literal, ok := value.Values[i].(*ast.BasicLit)
				if !ok {
					t.Fatalf("%s is not a string literal", name.Name)
				}
				text, err := strconv.Unquote(literal.Value)
				if err != nil {
					t.Fatal(err)
				}
				constants[name.Name] = text
			}
		}
	}
	if constants["msgPhoneUsingPCInternet"] != msgPhoneUsingPCInternet {
		t.Fatal("messages.go was not read")
	}
	for name, text := range constants {
		if !managerTexts[text] {
			t.Errorf("%s (%q) has no Manager* key with exactly that text in Strings.resx", name, text)
		}
	}
	if len(managerTexts) != len(constants) {
		t.Errorf("Strings.resx has %d distinct Manager* texts, want %d (one per constant in messages.go)", len(managerTexts), len(constants))
	}
}
