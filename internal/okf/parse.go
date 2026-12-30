// Package okf parses Open Knowledge Format concept documents.
package okf

import (
	"fmt"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// IsFile reports whether path has an extension used by OKF concepts.
func IsFile(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".md", ".okf":
		return true
	default:
		return false
	}
}

// IsReserved reports whether the filename is reserved by OKF v0.3.
func IsReserved(path string) bool {
	name := filepath.Base(path)
	return name == "index.md" || name == "log.md"
}

// ConceptFields returns the fields of a concept of the requested type.
// A nil map means the document is not a concept of that type.
func ConceptFields(path string, content []byte, expectedType string) (map[string]any, error) {
	if IsReserved(path) {
		return nil, nil
	}
	if _, ok := delimiterEnd(string(content), 0); !ok {
		return nil, nil
	}
	fields, body, err := Parse(content)
	if err != nil {
		return nil, err
	}
	typeName, ok := fields["type"].(string)
	if !ok || strings.TrimSpace(typeName) == "" || typeName != expectedType {
		return nil, nil
	}
	delete(fields, "type")
	fields["body"] = body
	return fields, nil
}

// MatchesEntity filters Markdown includes using OKF concept discovery rules.
// Other file formats retain their existing include semantics.
func MatchesEntity(path, expectedType string, readFile func(string) ([]byte, error)) (bool, error) {
	if !IsFile(path) {
		return true, nil
	}
	if IsReserved(path) {
		return false, nil
	}
	content, err := readFile(path)
	if err != nil {
		return false, err
	}
	fields, err := ConceptFields(path, content, expectedType)
	return fields != nil, err
}

// Parse extracts the YAML frontmatter and Markdown body from an OKF concept.
func Parse(content []byte) (map[string]any, string, error) {
	text := string(content)
	frontmatterStart, ok := delimiterEnd(text, 0)
	if !ok {
		return nil, "", fmt.Errorf("OKF document must begin with a YAML frontmatter delimiter")
	}

	frontmatterEnd, ok := nextDelimiter(text, frontmatterStart)
	if !ok {
		return nil, "", fmt.Errorf("OKF document has an unclosed YAML frontmatter block")
	}

	frontmatter := make(map[string]any)
	if err := yaml.Unmarshal([]byte(text[frontmatterStart:frontmatterEnd.start]), &frontmatter); err != nil {
		return nil, "", fmt.Errorf("parse OKF frontmatter: %w", err)
	}
	return frontmatter, text[frontmatterEnd.end:], nil
}

type delimiter struct {
	start int
	end   int
}

func nextDelimiter(text string, offset int) (delimiter, bool) {
	for offset <= len(text) {
		end, ok := delimiterEnd(text, offset)
		if ok {
			return delimiter{start: offset, end: end}, true
		}
		next := strings.IndexByte(text[offset:], '\n')
		if next < 0 {
			break
		}
		offset += next + 1
	}
	return delimiter{}, false
}

func delimiterEnd(text string, start int) (int, bool) {
	if start > len(text) {
		return 0, false
	}
	lineEnd := strings.IndexByte(text[start:], '\n')
	if lineEnd < 0 {
		lineEnd = len(text)
	} else {
		lineEnd += start
	}
	line := strings.TrimSuffix(text[start:lineEnd], "\r")
	if line != "---" {
		return 0, false
	}
	if lineEnd == len(text) {
		return lineEnd, true
	}
	return lineEnd + 1, true
}
