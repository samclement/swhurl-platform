package rules

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"text/template"
	"unicode"
	"unicode/utf8"
)

// TemplateFile is a regular file in a source or rendered tree. Path is relative and slash-separated.
type TemplateFile struct {
	Path       string
	Data       []byte
	Executable bool
}

type templateData struct {
	AppName, Description          string
	Kind, Database, API, Frontend string
}

const (
	templateManifest   = "template-manifest.json"
	MaxTemplateBytes   = 8 << 20
	MaxTemplateEntries = 1024
)

// Render derives a sorted file tree, selecting by manifest and evaluating only .tmpl bodies.
func (s TemplateSelection) Render(source []TemplateFile) ([]TemplateFile, error) {
	if err := CheckTemplateSize(source); err != nil {
		return nil, fmt.Errorf("invalid: app-template: source %w", err)
	}
	data := s.data
	omitted, err := omittedTemplateFiles(source, data)
	if err != nil {
		return nil, fmt.Errorf("invalid: app-template: %s: %w", templateManifest, err)
	}
	left := MaxTemplateBytes
	paths := make(map[string]bool) // true for files, false for directories
	var rendered []TemplateFile
	for _, file := range source {
		if file.Path == templateManifest {
			continue
		}
		dest, marked := strings.CutSuffix(file.Path, ".tmpl")
		if err := validateTemplateOutput(dest); err != nil {
			return nil, fmt.Errorf("invalid: app-template: %q: %w", file.Path, err)
		}
		if omitted[file.Path] {
			continue
		}
		if !addTemplatePath(paths, dest) {
			return nil, fmt.Errorf("invalid: app-template: output path collision at %q", dest)
		}
		body, err := renderTemplateBody(file.Data, marked, data, left)
		if err != nil {
			return nil, fmt.Errorf("invalid: app-template: %q: %w", file.Path, err)
		}
		left -= len(body)
		rendered = append(rendered, TemplateFile{Path: dest, Data: body, Executable: file.Executable})
	}
	if len(rendered) == 0 {
		return nil, fmt.Errorf("invalid: app-template: no files to render")
	}
	slices.SortFunc(rendered, func(a, b TemplateFile) int { return strings.Compare(a.Path, b.Path) })
	return rendered, nil
}

func omittedTemplateFiles(source []TemplateFile, data templateData) (map[string]bool, error) {
	i := slices.IndexFunc(source, func(file TemplateFile) bool { return file.Path == templateManifest })
	if i == -1 {
		return nil, nil
	}
	document := source[i].Data
	var entries []struct {
		Path   string `json:"path"`
		Answer string `json:"answer"`
		Equals string `json:"equals"`
	}
	decoder := json.NewDecoder(bytes.NewReader(document))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&entries); err != nil {
		return nil, err
	}
	if entries == nil || len(bytes.TrimSpace(document[decoder.InputOffset():])) != 0 {
		return nil, fmt.Errorf("expected one JSON array of file conditions")
	}
	omitted := make(map[string]bool, len(entries))
	for _, entry := range entries {
		if _, exists := omitted[entry.Path]; exists {
			return nil, fmt.Errorf("duplicate condition for %q", entry.Path)
		}
		if entry.Path == templateManifest || !slices.ContainsFunc(source, func(file TemplateFile) bool { return file.Path == entry.Path }) {
			return nil, fmt.Errorf("condition path %q is not a source file", entry.Path)
		}
		required := data
		if !required.setAnswer(entry.Answer, entry.Equals) {
			return nil, fmt.Errorf("invalid condition for %q: unsupported answer %q=%q", entry.Path, entry.Answer, entry.Equals)
		}
		omitted[entry.Path] = required != data
	}
	return omitted, nil
}

// CheckTemplateSize bounds aggregate file bytes and the file count, independent of the reader.
func CheckTemplateSize(source []TemplateFile) error {
	left := MaxTemplateBytes
	for _, file := range source {
		left -= len(file.Data)
		if left < 0 {
			return fmt.Errorf("exceeds byte limit")
		}
	}
	if len(source) > MaxTemplateEntries {
		return fmt.Errorf("exceeds entry limit")
	}
	return nil
}

var appNamePattern = regexp.MustCompile(`^[a-z]([a-z0-9-]{0,38}[a-z0-9])?$`)

func newTemplateData(app, description string, answers map[string]string) (templateData, error) {
	app = strings.TrimSpace(app)
	if app == "notify" {
		return templateData{}, fmt.Errorf("invalid: app-template: notify is reserved for the platform notification service, not an app DNS label")
	}
	if !appNamePattern.MatchString(app) {
		return templateData{}, fmt.Errorf("invalid: app-template: app name must be a DNS label of at most 40 characters")
	}
	description, err := templateDescription(description)
	if err != nil {
		return templateData{}, err
	}
	data := templateData{AppName: app, Description: description, Frontend: "none"}
	for _, key := range slices.Sorted(maps.Keys(answers)) {
		if !data.setAnswer(key, answers[key]) {
			return templateData{}, fmt.Errorf("invalid: app-template: unsupported type answer %q", key)
		}
	}
	if data.Kind == "" || data.Database == "" || data.API == "" {
		return templateData{}, fmt.Errorf("invalid: app-template: type must state kind, database and api")
	}
	return data, nil
}

func templateDescription(description string) (string, error) {
	description = strings.TrimSpace(description)
	if description == "" {
		return "A swhurl app", nil
	}
	if utf8.RuneCountInString(description) > 200 || !utf8.ValidString(description) ||
		strings.IndexFunc(description, unicode.IsControl) >= 0 || strings.Join(strings.Fields(description), " ") != description {
		return "", fmt.Errorf("invalid: app-template: description must be one line of at most 200 characters, with single spaces")
	}
	return description, nil
}

func (data *templateData) setAnswer(key, value string) bool {
	switch key {
	case "kind":
		data.Kind = value
		return value == "web" || value == "worker"
	case "database":
		data.Database = value
		return value == "none" || value == "sqlite"
	case "api":
		data.API = value
		return value == "none" || value == "openapi"
	case "frontend":
		data.Frontend = value
		return value == "none" || value == "vite"
	default:
		return false
	}
}

// UnsafeTemplatePath is an input refusal, distinct from an adapter failing to read or write.
type UnsafeTemplatePath struct{ Reason string }

func (e *UnsafeTemplatePath) Error() string { return e.Reason }

// ValidateTemplatePath rejects unsafe names before reading source entries or writing output.
func ValidateTemplatePath(path string) error {
	if len(path) > 1024 || !utf8.ValidString(path) || strings.IndexFunc(path, unicode.IsControl) >= 0 {
		return &UnsafeTemplatePath{fmt.Sprintf("unsafe template path %q", path)}
	}
	for _, part := range strings.Split(path, "/") {
		if unsafeTemplateComponent(part) {
			return &UnsafeTemplatePath{fmt.Sprintf("unsafe output path component %q", part)}
		}
		if strings.Contains(part, "[[") || strings.Contains(part, "{{") {
			return &UnsafeTemplatePath{fmt.Sprintf("template expression in path component %q", part)}
		}
	}
	return nil
}

func unsafeTemplateComponent(part string) bool {
	return part == "" || part == "." || part == ".." || strings.EqualFold(strings.TrimRight(part, " ."), ".git") ||
		strings.ContainsAny(part, "\\:")
}

func validateTemplateOutput(path string) error {
	first, _, _ := strings.Cut(path, "/")
	if strings.EqualFold(strings.TrimRight(first, " ."), templateProvenance) {
		return fmt.Errorf("path is reserved for source provenance")
	}
	return ValidateTemplatePath(path)
}

func addTemplatePath(paths map[string]bool, name string) bool {
	if _, exists := paths[name]; exists {
		return false
	}
	paths[name] = true
	for end := strings.LastIndexByte(name, '/'); end >= 0; end = strings.LastIndexByte(name, '/') {
		name = name[:end]
		if paths[name] {
			return false
		}
		paths[name] = false
	}
	return true
}

func renderTemplateBody(body []byte, marked bool, data templateData, limit int) ([]byte, error) {
	if !marked {
		if len(body) > limit {
			return nil, fmt.Errorf("rendered output exceeds byte limit")
		}
		return slices.Clone(body), nil
	}
	text, err := template.New("app").Delims("[[", "]]").Funcs(template.FuncMap{
		"json": func(s string) (string, error) {
			encoded, err := json.Marshal(s)
			return string(encoded), err
		},
		"replace": strings.ReplaceAll,
	}).Parse(string(body))
	if err != nil {
		return nil, err
	}
	out := templateOutput{left: limit}
	err = text.Execute(&out, data)
	return out.buffer.Bytes(), err
}

// templateOutput bounds bytes written by text/template, not its intermediate allocations.
type templateOutput struct {
	buffer bytes.Buffer
	left   int
}

func (out *templateOutput) Write(p []byte) (int, error) {
	if len(p) > out.left {
		return 0, fmt.Errorf("rendered output exceeds byte limit")
	}
	out.left -= len(p)
	return out.buffer.Write(p)
}
