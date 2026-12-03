package main

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const pkgJSONPath = "package.json"

type manifest struct {
	Name        string `json:"name"`
	DisplayName string `json:"displayName"`
	Version     string `json:"version"`
	Publisher   string `json:"publisher"`
	Contributes struct {
		Languages []struct {
			ID            string   `json:"id"`
			Extensions    []string `json:"extensions"`
			Configuration string   `json:"configuration"`
		} `json:"languages"`
		Grammars []struct {
			Language  string `json:"language"`
			ScopeName string `json:"scopeName"`
			Path      string `json:"path"`
		} `json:"grammars"`
	} `json:"contributes"`
}

func main() {
	check := flag.Bool("check", false, "verify generated files are up to date without writing")
	flag.Parse()

	if err := run(*check); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run(check bool) error {
	pkg, err := loadAndValidateManifest()
	if err != nil {
		return err
	}

	knownScopes := make(map[string]bool, len(pkg.Contributes.Grammars))
	for _, g := range pkg.Contributes.Grammars {
		knownScopes[g.ScopeName] = true
	}

	for _, l := range pkg.Contributes.Languages {
		if err := validateJSON(filepath.Clean(l.Configuration)); err != nil {
			return err
		}
	}

	for _, gDecl := range pkg.Contributes.Grammars {
		jsonPath := filepath.Clean(gDecl.Path)
		plistPath := strings.TrimSuffix(jsonPath, ".json")
		if plistPath == jsonPath {
			return fmt.Errorf("grammar path %s does not end with .json", jsonPath)
		}

		rawGrammar, err := os.ReadFile(jsonPath)
		if err != nil {
			return err
		}
		var grammar map[string]any
		if err := json.Unmarshal(rawGrammar, &grammar); err != nil {
			return fmt.Errorf("parse %s: %w", jsonPath, err)
		}
		if err := validateGrammar(jsonPath, gDecl.ScopeName, grammar, knownScopes); err != nil {
			return err
		}

		plistBytes, err := renderPlist(grammar)
		if err != nil {
			return err
		}

		if check {
			existing, err := os.ReadFile(plistPath)
			if err != nil {
				return fmt.Errorf("read %s: %w (run `go run scripts/gen.go`)", plistPath, err)
			}
			if !bytes.Equal(existing, plistBytes) {
				return fmt.Errorf("%s is out of date; run `go run scripts/gen.go`", plistPath)
			}
		} else {
			if err := os.WriteFile(plistPath, plistBytes, 0o644); err != nil {
				return err
			}
			fmt.Printf("Generated %s (%d bytes)\n", plistPath, len(plistBytes))
		}
	}

	if check {
		fmt.Printf("OK: manifest, %d language configuration(s), and %d grammar(s) + plist(s) are valid and in sync.\n",
			len(pkg.Contributes.Languages), len(pkg.Contributes.Grammars))
	} else {
		fmt.Printf("Validated %s (%d language(s), %d grammar(s)).\n",
			pkgJSONPath, len(pkg.Contributes.Languages), len(pkg.Contributes.Grammars))
	}
	return nil
}

func validateJSON(path string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var v any
	if err := json.Unmarshal(b, &v); err != nil {
		return fmt.Errorf("parse %s: %w", path, err)
	}
	return nil
}

func loadAndValidateManifest() (*manifest, error) {
	b, err := os.ReadFile(pkgJSONPath)
	if err != nil {
		return nil, err
	}
	var pkg manifest
	if err := json.Unmarshal(b, &pkg); err != nil {
		return nil, fmt.Errorf("parse %s: %w", pkgJSONPath, err)
	}
	if pkg.Name == "" || pkg.DisplayName == "" || pkg.Version == "" || pkg.Publisher == "" {
		return nil, fmt.Errorf("%s missing required metadata fields", pkgJSONPath)
	}
	if len(pkg.Contributes.Languages) == 0 || len(pkg.Contributes.Grammars) == 0 {
		return nil, fmt.Errorf("%s must declare contributes.languages and contributes.grammars", pkgJSONPath)
	}
	langIDs := make(map[string]bool, len(pkg.Contributes.Languages))
	for _, l := range pkg.Contributes.Languages {
		if l.ID == "" || len(l.Extensions) == 0 {
			return nil, fmt.Errorf("%s has language missing id or extensions", pkgJSONPath)
		}
		langIDs[l.ID] = true
		if _, err := os.Stat(filepath.Clean(l.Configuration)); err != nil {
			return nil, fmt.Errorf("missing language configuration %s: %w", l.Configuration, err)
		}
	}
	for _, g := range pkg.Contributes.Grammars {
		if g.Language == "" || g.ScopeName == "" || g.Path == "" {
			return nil, fmt.Errorf("%s has grammar missing language, scopeName, or path", pkgJSONPath)
		}
		if !langIDs[g.Language] {
			return nil, fmt.Errorf("%s grammar %s references undeclared language %q", pkgJSONPath, g.ScopeName, g.Language)
		}
		if _, err := os.Stat(filepath.Clean(g.Path)); err != nil {
			return nil, fmt.Errorf("missing grammar %s: %w", g.Path, err)
		}
	}
	return &pkg, nil
}

func validateGrammar(path, expectedScope string, g map[string]any, knownScopes map[string]bool) error {
	if g["scopeName"] != expectedScope {
		return fmt.Errorf("%s: unexpected scopeName %v (want %s)", path, g["scopeName"], expectedScope)
	}
	repo, ok := g["repository"].(map[string]any)
	if !ok {
		return fmt.Errorf("%s: missing repository object", path)
	}
	// Verify every #include target exists in repository and cross-grammar includes resolve.
	var checkIncludes func(any) error
	checkIncludes = func(node any) error {
		switch v := node.(type) {
		case map[string]any:
			if inc, ok := v["include"].(string); ok {
				if strings.HasPrefix(inc, "#") {
					key := strings.TrimPrefix(inc, "#")
					if _, exists := repo[key]; !exists {
						return fmt.Errorf("%s: unresolved repository include %s", path, inc)
					}
				} else if inc != "$self" && inc != "$base" && !knownScopes[inc] {
					return fmt.Errorf("%s: unknown external grammar include %s", path, inc)
				}
			}
			for _, child := range v {
				if err := checkIncludes(child); err != nil {
					return err
				}
			}
		case []any:
			for _, child := range v {
				if err := checkIncludes(child); err != nil {
					return err
				}
			}
		}
		return nil
	}
	return checkIncludes(g)
}

func renderPlist(grammar map[string]any) ([]byte, error) {
	// Strip JSON-schema-only key for TextMate plist output.
	clean := make(map[string]any, len(grammar))
	for k, v := range grammar {
		if k == "$schema" {
			continue
		}
		clean[k] = v
	}

	var buf bytes.Buffer
	buf.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n")
	buf.WriteString("<!DOCTYPE plist PUBLIC \"-//Apple//DTD PLIST 1.0//EN\" \"http://www.apple.com/DTDs/PropertyList-1.0.dtd\">\n")
	buf.WriteString("<plist version=\"1.0\">\n")
	if err := writePlistValue(&buf, clean, 0); err != nil {
		return nil, err
	}
	buf.WriteString("</plist>\n")
	return buf.Bytes(), nil
}

func writePlistValue(buf *bytes.Buffer, v any, indent int) error {
	pad := strings.Repeat("\t", indent)
	switch val := v.(type) {
	case map[string]any:
		buf.WriteString(pad + "<dict>\n")
		keys := make([]string, 0, len(val))
		for k := range val {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			buf.WriteString(pad + "\t<key>")
			if err := xml.EscapeText(buf, []byte(k)); err != nil {
				return err
			}
			buf.WriteString("</key>\n")
			if err := writePlistValue(buf, val[k], indent+1); err != nil {
				return err
			}
		}
		buf.WriteString(pad + "</dict>\n")
	case []any:
		buf.WriteString(pad + "<array>\n")
		for _, item := range val {
			if err := writePlistValue(buf, item, indent+1); err != nil {
				return err
			}
		}
		buf.WriteString(pad + "</array>\n")
	case string:
		buf.WriteString(pad + "<string>")
		if err := xml.EscapeText(buf, []byte(val)); err != nil {
			return err
		}
		buf.WriteString("</string>\n")
	case bool:
		if val {
			buf.WriteString(pad + "<true/>\n")
		} else {
			buf.WriteString(pad + "<false/>\n")
		}
	default:
		return fmt.Errorf("unsupported plist value type %T", v)
	}
	return nil
}
