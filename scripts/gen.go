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

const (
	grammarJSONPath = "syntaxes/kyogre.tmLanguage.json"
	grammarPlist    = "syntaxes/kyogre.tmLanguage"
	pkgJSONPath     = "package.json"
	langCfgPath     = "language-configuration.json"
)

func main() {
	check := flag.Bool("check", false, "verify generated files are up to date without writing")
	flag.Parse()

	if err := run(*check); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run(check bool) error {
	rawGrammar, err := os.ReadFile(grammarJSONPath)
	if err != nil {
		return err
	}
	var grammar map[string]any
	if err := json.Unmarshal(rawGrammar, &grammar); err != nil {
		return fmt.Errorf("parse %s: %w", grammarJSONPath, err)
	}
	if err := validateGrammar(grammar); err != nil {
		return err
	}
	if err := validateManifest(); err != nil {
		return err
	}
	if err := validateJSON(langCfgPath); err != nil {
		return err
	}

	plistBytes, err := renderPlist(grammar)
	if err != nil {
		return err
	}

	if check {
		existing, err := os.ReadFile(grammarPlist)
		if err != nil {
			return fmt.Errorf("read %s: %w (run `go run scripts/gen.go`)", grammarPlist, err)
		}
		if !bytes.Equal(existing, plistBytes) {
			return fmt.Errorf("%s is out of date; run `go run scripts/gen.go`", grammarPlist)
		}
		fmt.Println("OK: manifest, language-configuration, grammar JSON, and plist are valid and in sync.")
		return nil
	}

	if err := os.WriteFile(grammarPlist, plistBytes, 0o644); err != nil {
		return err
	}
	fmt.Printf("Generated %s (%d bytes) and validated extension metadata.\n", grammarPlist, len(plistBytes))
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

func validateManifest() error {
	b, err := os.ReadFile(pkgJSONPath)
	if err != nil {
		return err
	}
	var pkg struct {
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
	if err := json.Unmarshal(b, &pkg); err != nil {
		return fmt.Errorf("parse %s: %w", pkgJSONPath, err)
	}
	if pkg.Name == "" || pkg.DisplayName == "" || pkg.Version == "" || pkg.Publisher == "" {
		return fmt.Errorf("%s missing required metadata fields", pkgJSONPath)
	}
	if len(pkg.Contributes.Languages) == 0 || len(pkg.Contributes.Grammars) == 0 {
		return fmt.Errorf("%s must declare contributes.languages and contributes.grammars", pkgJSONPath)
	}
	for _, l := range pkg.Contributes.Languages {
		if _, err := os.Stat(filepath.Clean(l.Configuration)); err != nil {
			return fmt.Errorf("missing language configuration %s: %w", l.Configuration, err)
		}
	}
	for _, g := range pkg.Contributes.Grammars {
		if _, err := os.Stat(filepath.Clean(g.Path)); err != nil {
			return fmt.Errorf("missing grammar %s: %w", g.Path, err)
		}
	}
	return nil
}

func validateGrammar(g map[string]any) error {
	if g["scopeName"] != "source.kyogre" {
		return fmt.Errorf("unexpected scopeName: %v", g["scopeName"])
	}
	repo, ok := g["repository"].(map[string]any)
	if !ok {
		return fmt.Errorf("missing repository object")
	}
	// Verify every #include target exists in repository.
	var checkIncludes func(any) error
	checkIncludes = func(node any) error {
		switch v := node.(type) {
		case map[string]any:
			if inc, ok := v["include"].(string); ok && strings.HasPrefix(inc, "#") {
				key := strings.TrimPrefix(inc, "#")
				if _, exists := repo[key]; !exists {
					return fmt.Errorf("unresolved repository include: %s", inc)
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
