package main

// ParseSwagger / ImportSwagger — OpenAPI 2.0 (Swagger) and 3.0 spec importer.
//
// Given a JSON or YAML spec, it generates a SavedRequest template for each
// path+method combination. IDs are left empty so the frontend can let the
// user pick which endpoints to save before calling SaveRequest on each.
//
// Path parameters ({id}) are rewritten to loadcell template syntax ({{id}})
// so users can supply their values via the Variables panel and have them
// substituted at send / test time.

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// schemaType is a JSON Schema "type". OpenAPI 3.1 allows a list such as
// ["string", "null"], in which case the first non-null entry is used.
type schemaType string

func (t *schemaType) UnmarshalJSON(b []byte) error {
	var one string
	if err := json.Unmarshal(b, &one); err == nil {
		*t = schemaType(one)
		return nil
	}
	var many []string
	if err := json.Unmarshal(b, &many); err != nil {
		return err
	}
	*t = firstNonNull(many)
	return nil
}

func (t *schemaType) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.SequenceNode {
		var many []string
		if err := n.Decode(&many); err != nil {
			return err
		}
		*t = firstNonNull(many)
		return nil
	}
	return n.Decode((*string)(t))
}

func firstNonNull(types []string) schemaType {
	for _, t := range types {
		if t != "null" {
			return schemaType(t)
		}
	}
	return ""
}

// ─── OpenAPI 2.0 (Swagger) types ─────────────────────────────────────────

type oa2Doc struct {
	Swagger  string                 `json:"swagger"  yaml:"swagger"`
	Host     string                 `json:"host"     yaml:"host"`
	BasePath string                 `json:"basePath" yaml:"basePath"`
	Schemes  []string               `json:"schemes"  yaml:"schemes"`
	Consumes []string               `json:"consumes" yaml:"consumes"`
	Produces []string               `json:"produces" yaml:"produces"`
	Paths    map[string]oa2PathItem `json:"paths"    yaml:"paths"`
}

type oa2PathItem struct {
	Get     *oa2Operation `json:"get"     yaml:"get"`
	Post    *oa2Operation `json:"post"    yaml:"post"`
	Put     *oa2Operation `json:"put"     yaml:"put"`
	Patch   *oa2Operation `json:"patch"   yaml:"patch"`
	Delete  *oa2Operation `json:"delete"  yaml:"delete"`
	Head    *oa2Operation `json:"head"    yaml:"head"`
	Options *oa2Operation `json:"options" yaml:"options"`
}

type oa2Operation struct {
	OperationID string     `json:"operationId" yaml:"operationId"`
	Summary     string     `json:"summary"     yaml:"summary"`
	Tags        []string   `json:"tags"        yaml:"tags"`
	Consumes    []string   `json:"consumes"    yaml:"consumes"`
	Produces    []string   `json:"produces"    yaml:"produces"`
	Parameters  []oa2Param `json:"parameters"  yaml:"parameters"`
}

type oa2Param struct {
	In     string     `json:"in"     yaml:"in"`
	Name   string     `json:"name"   yaml:"name"`
	Schema *oa2Schema `json:"schema" yaml:"schema"`
}

type oa2Schema struct {
	Type       schemaType            `json:"type"       yaml:"type"`
	Format     string                `json:"format"     yaml:"format"`
	Ref        string                `json:"$ref"       yaml:"$ref"`
	Example    interface{}           `json:"example"    yaml:"example"`
	Properties map[string]*oa2Schema `json:"properties" yaml:"properties"`
	Items      *oa2Schema            `json:"items"      yaml:"items"`
}

// ─── OpenAPI 3.0 types ───────────────────────────────────────────────────

type oa3Doc struct {
	OpenAPI string                 `json:"openapi" yaml:"openapi"`
	Servers []oa3Server            `json:"servers" yaml:"servers"`
	Paths   map[string]oa3PathItem `json:"paths"   yaml:"paths"`
}

type oa3Server struct {
	URL string `json:"url" yaml:"url"`
}

type oa3PathItem struct {
	Get     *oa3Operation `json:"get"     yaml:"get"`
	Post    *oa3Operation `json:"post"    yaml:"post"`
	Put     *oa3Operation `json:"put"     yaml:"put"`
	Patch   *oa3Operation `json:"patch"   yaml:"patch"`
	Delete  *oa3Operation `json:"delete"  yaml:"delete"`
	Head    *oa3Operation `json:"head"    yaml:"head"`
	Options *oa3Operation `json:"options" yaml:"options"`
}

type oa3Operation struct {
	OperationID string          `json:"operationId" yaml:"operationId"`
	Summary     string          `json:"summary"     yaml:"summary"`
	Tags        []string        `json:"tags"        yaml:"tags"`
	Parameters  []oa3Param      `json:"parameters"  yaml:"parameters"`
	RequestBody *oa3RequestBody `json:"requestBody" yaml:"requestBody"`
}

type oa3Param struct {
	In     string     `json:"in"     yaml:"in"`
	Name   string     `json:"name"   yaml:"name"`
	Schema *oa3Schema `json:"schema" yaml:"schema"`
}

type oa3RequestBody struct {
	Content map[string]oa3MediaType `json:"content" yaml:"content"`
}

type oa3MediaType struct {
	Schema  *oa3Schema  `json:"schema"  yaml:"schema"`
	Example interface{} `json:"example" yaml:"example"`
}

type oa3Schema struct {
	Type       schemaType            `json:"type"       yaml:"type"`
	Format     string                `json:"format"     yaml:"format"`
	Ref        string                `json:"$ref"       yaml:"$ref"`
	Example    interface{}           `json:"example"    yaml:"example"`
	Properties map[string]*oa3Schema `json:"properties" yaml:"properties"`
	Items      *oa3Schema            `json:"items"      yaml:"items"`
}

// ─── Entry point ─────────────────────────────────────────────────────────

// ParseSwagger parses a Swagger 2.0 or OpenAPI 3.0 spec in JSON or YAML
// format and returns unsaved SavedRequest templates (ID is empty).
func ParseSwagger(contents string) ([]SavedRequest, error) {
	trimmed := strings.TrimSpace(contents)
	if trimmed == "" {
		return nil, fmt.Errorf("spec is empty")
	}

	// Sniff format from the first non-whitespace character.
	isJSON := strings.HasPrefix(trimmed, "{")

	// --- detect version ---
	var version struct {
		Swagger string `json:"swagger" yaml:"swagger"`
		OpenAPI string `json:"openapi" yaml:"openapi"`
	}
	if isJSON {
		if err := json.Unmarshal([]byte(trimmed), &version); err != nil {
			return nil, fmt.Errorf("invalid JSON: %w", err)
		}
	} else {
		if err := yaml.Unmarshal([]byte(trimmed), &version); err != nil {
			return nil, fmt.Errorf("invalid YAML: %w", err)
		}
	}

	switch {
	case strings.HasPrefix(version.Swagger, "2"):
		return parseOA2([]byte(trimmed), isJSON)
	case strings.HasPrefix(version.OpenAPI, "3"):
		return parseOA3([]byte(trimmed), isJSON)
	default:
		return nil, fmt.Errorf("unrecognised spec: must have \"swagger\": \"2.x\" or \"openapi\": \"3.x\" at the top level")
	}
}

// ─── OA 2.0 ──────────────────────────────────────────────────────────────

func parseOA2(data []byte, isJSON bool) ([]SavedRequest, error) {
	var doc oa2Doc
	if isJSON {
		if err := json.Unmarshal(data, &doc); err != nil {
			return nil, fmt.Errorf("swagger 2.0 parse error: %w", err)
		}
	} else {
		if err := yaml.Unmarshal(data, &doc); err != nil {
			return nil, fmt.Errorf("swagger 2.0 parse error: %w", err)
		}
	}

	// Build base URL.
	scheme := "https"
	if len(doc.Schemes) > 0 {
		scheme = doc.Schemes[0]
	}
	basePath := strings.TrimRight(doc.BasePath, "/")
	var baseURL string
	if doc.Host != "" {
		baseURL = scheme + "://" + doc.Host + basePath
	}

	paths := sortedKeys(doc.Paths)
	var out []SavedRequest
	for _, path := range paths {
		item := doc.Paths[path]
		converted := convertPathParams(path)
		for _, x := range oa2Ops(item) {
			if x.op == nil {
				continue
			}
			out = append(out, oa2Request(doc, path, converted, baseURL, x.method, x.op))
		}
	}
	return out, nil
}

type oa2Op struct {
	method string
	op     *oa2Operation
}

func oa2Ops(item oa2PathItem) []oa2Op {
	return []oa2Op{
		{"GET", item.Get},
		{"POST", item.Post},
		{"PUT", item.Put},
		{"PATCH", item.Patch},
		{"DELETE", item.Delete},
		{"HEAD", item.Head},
		{"OPTIONS", item.Options},
	}
}

func oa2Request(doc oa2Doc, rawPath, converted, baseURL, method string, op *oa2Operation) SavedRequest {
	url := baseURL + converted

	// Build headers.
	headers := oa2Headers(doc, method, op)

	// Build body.
	body := oa2Body(method, op)

	// Request name: prefer operationId → summary → "METHOD /path".
	name := op.OperationID
	if name == "" {
		name = op.Summary
	}
	if name == "" {
		name = method + " " + rawPath
	}

	return SavedRequest{
		Name:    name,
		Method:  method,
		URL:     url,
		Headers: headers,
		Body:    body,
	}
}

func oa2Headers(doc oa2Doc, method string, op *oa2Operation) []HeaderKV {
	var hs []HeaderKV

	// Content-Type from consumes (op overrides doc-level).
	consumes := op.Consumes
	if len(consumes) == 0 {
		consumes = doc.Consumes
	}
	if bodyMethod(method) && len(consumes) > 0 {
		for _, ct := range consumes {
			if strings.Contains(ct, "json") {
				hs = append(hs, HeaderKV{Key: "Content-Type", Value: ct})
				break
			}
		}
		if len(hs) == 0 {
			hs = append(hs, HeaderKV{Key: "Content-Type", Value: consumes[0]})
		}
	}

	// Accept from produces.
	produces := op.Produces
	if len(produces) == 0 {
		produces = doc.Produces
	}
	if len(produces) > 0 {
		for _, ct := range produces {
			if strings.Contains(ct, "json") {
				hs = append(hs, HeaderKV{Key: "Accept", Value: ct})
				break
			}
		}
		if !hasHeader(hs, "Accept") {
			hs = append(hs, HeaderKV{Key: "Accept", Value: produces[0]})
		}
	}

	// Explicit header parameters.
	for _, p := range op.Parameters {
		if p.In != "header" {
			continue
		}
		val := ""
		if p.Schema != nil && p.Schema.Example != nil {
			val = fmt.Sprintf("%v", p.Schema.Example)
		}
		hs = append(hs, HeaderKV{Key: p.Name, Value: val})
	}

	return hs
}

func oa2Body(method string, op *oa2Operation) string {
	if !bodyMethod(method) {
		return ""
	}
	for _, p := range op.Parameters {
		if p.In != "body" || p.Schema == nil {
			continue
		}
		ex := oa2SchemaExample(p.Schema, 0)
		if ex == nil {
			return "{}"
		}
		b, err := json.MarshalIndent(ex, "", "  ")
		if err != nil {
			return "{}"
		}
		return string(b)
	}
	return ""
}

func oa2SchemaExample(s *oa2Schema, depth int) interface{} {
	if s == nil || depth > 4 {
		return nil
	}
	if s.Ref != "" || s.Type == "" {
		return nil // can't resolve $ref here; return nil → caller uses {}
	}
	if s.Example != nil {
		return s.Example
	}
	return schemaExampleForType(string(s.Type), s.Format, func() interface{} {
		if s.Items != nil {
			return oa2SchemaExample(s.Items, depth+1)
		}
		return nil
	}, func() map[string]interface{} {
		obj := make(map[string]interface{}, len(s.Properties))
		for k, v := range s.Properties {
			obj[k] = oa2SchemaExample(v, depth+1)
		}
		return obj
	})
}

// ─── OA 3.0 ──────────────────────────────────────────────────────────────

func parseOA3(data []byte, isJSON bool) ([]SavedRequest, error) {
	var doc oa3Doc
	if isJSON {
		if err := json.Unmarshal(data, &doc); err != nil {
			return nil, fmt.Errorf("openapi 3.0 parse error: %w", err)
		}
	} else {
		if err := yaml.Unmarshal(data, &doc); err != nil {
			return nil, fmt.Errorf("openapi 3.0 parse error: %w", err)
		}
	}

	baseURL := ""
	if len(doc.Servers) > 0 {
		baseURL = strings.TrimRight(doc.Servers[0].URL, "/")
	}

	paths := sortedKeys(doc.Paths)
	var out []SavedRequest
	for _, path := range paths {
		item := doc.Paths[path]
		converted := convertPathParams(path)
		for _, x := range oa3Ops(item) {
			if x.op == nil {
				continue
			}
			out = append(out, oa3Request(path, converted, baseURL, x.method, x.op))
		}
	}
	return out, nil
}

type oa3Op struct {
	method string
	op     *oa3Operation
}

func oa3Ops(item oa3PathItem) []oa3Op {
	return []oa3Op{
		{"GET", item.Get},
		{"POST", item.Post},
		{"PUT", item.Put},
		{"PATCH", item.Patch},
		{"DELETE", item.Delete},
		{"HEAD", item.Head},
		{"OPTIONS", item.Options},
	}
}

func oa3Request(rawPath, converted, baseURL, method string, op *oa3Operation) SavedRequest {
	url := baseURL + converted

	headers := oa3Headers(method, op)
	body := oa3Body(method, op)

	name := op.OperationID
	if name == "" {
		name = op.Summary
	}
	if name == "" {
		name = method + " " + rawPath
	}

	return SavedRequest{
		Name:    name,
		Method:  method,
		URL:     url,
		Headers: headers,
		Body:    body,
	}
}

func oa3Headers(method string, op *oa3Operation) []HeaderKV {
	var hs []HeaderKV

	// If there's a JSON request body, add Content-Type.
	if bodyMethod(method) && op.RequestBody != nil {
		for ct := range op.RequestBody.Content {
			if strings.Contains(ct, "json") {
				hs = append(hs, HeaderKV{Key: "Content-Type", Value: "application/json"})
				break
			}
		}
		if !hasHeader(hs, "Content-Type") && len(op.RequestBody.Content) > 0 {
			for ct := range op.RequestBody.Content {
				hs = append(hs, HeaderKV{Key: "Content-Type", Value: ct})
				break
			}
		}
	}

	// Explicit header parameters.
	for _, p := range op.Parameters {
		if p.In != "header" {
			continue
		}
		val := ""
		if p.Schema != nil && p.Schema.Example != nil {
			val = fmt.Sprintf("%v", p.Schema.Example)
		}
		hs = append(hs, HeaderKV{Key: p.Name, Value: val})
	}

	return hs
}

func oa3Body(method string, op *oa3Operation) string {
	if !bodyMethod(method) || op.RequestBody == nil {
		return ""
	}
	// Try JSON content types in preference order.
	preferred := []string{"application/json", "application/json; charset=utf-8"}
	for _, ct := range preferred {
		if mt, ok := op.RequestBody.Content[ct]; ok {
			return oa3MediaExample(mt)
		}
	}
	// Fall back to any json-ish content type.
	for ct, mt := range op.RequestBody.Content {
		if strings.Contains(ct, "json") {
			return oa3MediaExample(mt)
		}
	}
	return ""
}

func oa3MediaExample(mt oa3MediaType) string {
	if mt.Example != nil {
		b, err := json.MarshalIndent(mt.Example, "", "  ")
		if err == nil {
			return string(b)
		}
	}
	if mt.Schema == nil {
		return "{}"
	}
	ex := oa3SchemaExample(mt.Schema, 0)
	if ex == nil {
		return "{}"
	}
	b, err := json.MarshalIndent(ex, "", "  ")
	if err != nil {
		return "{}"
	}
	return string(b)
}

func oa3SchemaExample(s *oa3Schema, depth int) interface{} {
	if s == nil || depth > 4 {
		return nil
	}
	if s.Ref != "" || s.Type == "" {
		return nil
	}
	if s.Example != nil {
		return s.Example
	}
	return schemaExampleForType(string(s.Type), s.Format, func() interface{} {
		if s.Items != nil {
			return oa3SchemaExample(s.Items, depth+1)
		}
		return nil
	}, func() map[string]interface{} {
		obj := make(map[string]interface{}, len(s.Properties))
		for k, v := range s.Properties {
			obj[k] = oa3SchemaExample(v, depth+1)
		}
		return obj
	})
}

// ─── Shared helpers ───────────────────────────────────────────────────────

// convertPathParams rewrites OpenAPI path parameters from {name} to {{name}}
// so they slot into loadcell's template syntax. Users can define corresponding
// variables in the Variables panel to supply concrete values at test time.
func convertPathParams(path string) string {
	var b strings.Builder
	b.Grow(len(path) + 8)
	for i := 0; i < len(path); i++ {
		switch path[i] {
		case '{':
			b.WriteString("{{")
		case '}':
			b.WriteString("}}")
		default:
			b.WriteByte(path[i])
		}
	}
	return b.String()
}

// schemaExampleForType generates a plausible example value for a given JSON
// Schema type + format, delegating array/object construction to caller-
// supplied closures (so it works for both OA2 and OA3 schema types).
func schemaExampleForType(
	typ, format string,
	itemFn func() interface{},
	propFn func() map[string]interface{},
) interface{} {
	switch typ {
	case "object":
		props := propFn()
		if len(props) == 0 {
			return map[string]interface{}{}
		}
		return props
	case "array":
		item := itemFn()
		if item == nil {
			return []interface{}{}
		}
		return []interface{}{item}
	case "string":
		switch format {
		case "date-time":
			return "2024-01-01T00:00:00Z"
		case "date":
			return "2024-01-01"
		case "time":
			return "00:00:00"
		case "email":
			return "user@example.com"
		case "uuid":
			return "{{uuid}}"
		case "uri", "url":
			return "https://example.com"
		case "password":
			return "secret"
		default:
			return ""
		}
	case "integer", "number":
		return 0
	case "boolean":
		return false
	default:
		return nil
	}
}

func bodyMethod(method string) bool {
	switch strings.ToUpper(method) {
	case "POST", "PUT", "PATCH":
		return true
	}
	return false
}

func hasHeader(hs []HeaderKV, key string) bool {
	for _, h := range hs {
		if strings.EqualFold(h.Key, key) {
			return true
		}
	}
	return false
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
