package main

import (
	"encoding/json"
	"strings"
	"testing"
)

// find returns the first request whose Name matches, or fails the test.
func find(t *testing.T, reqs []SavedRequest, name string) SavedRequest {
	t.Helper()
	for _, r := range reqs {
		if r.Name == name {
			return r
		}
	}
	t.Fatalf("no request named %q in %d results", name, len(reqs))
	return SavedRequest{}
}

func dump(t *testing.T, reqs []SavedRequest) {
	t.Helper()
	for _, r := range reqs {
		t.Logf("  %-7s %-28s name=%q headers=%v body=%q", r.Method, r.URL, r.Name, r.Headers, r.Body)
	}
}

// ─── OpenAPI 3.0, JSON ──────────────────────────────────────────────────
const oa3JSON = `{
  "openapi": "3.0.0",
  "servers": [{ "url": "https://api.example.com/v1" }],
  "paths": {
    "/users": {
      "get": { "operationId": "listUsers", "summary": "List users" },
      "post": {
        "operationId": "createUser",
        "requestBody": {
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "properties": {
                  "name":   { "type": "string" },
                  "email":  { "type": "string", "format": "email" },
                  "age":    { "type": "integer" },
                  "active": { "type": "boolean" }
                }
              }
            }
          }
        }
      }
    },
    "/users/{id}": {
      "get": { "operationId": "getUser" },
      "delete": { "operationId": "deleteUser" }
    },
    "/refbody": {
      "post": {
        "operationId": "refBody",
        "requestBody": {
          "content": {
            "application/json": { "schema": { "$ref": "#/components/schemas/Pet" } }
          }
        }
      }
    }
  }
}`

func TestParseOA3JSON(t *testing.T) {
	reqs, err := ParseSwagger(oa3JSON)
	if err != nil {
		t.Fatalf("ParseSwagger: %v", err)
	}
	dump(t, reqs)

	// 5 operations: listUsers, createUser, getUser, deleteUser, refBody.
	if len(reqs) != 5 {
		t.Errorf("expected 5 requests, got %d", len(reqs))
	}

	// Path param conversion {id} -> {{id}}
	get := find(t, reqs, "getUser")
	if get.URL != "https://api.example.com/v1/users/{{id}}" {
		t.Errorf("getUser URL = %q, want .../users/{{id}}", get.URL)
	}
	if get.Method != "GET" {
		t.Errorf("getUser method = %q", get.Method)
	}

	// POST body: generated example from schema, Content-Type header.
	post := find(t, reqs, "createUser")
	if !hasHeader(post.Headers, "Content-Type") {
		t.Errorf("createUser missing Content-Type header: %v", post.Headers)
	}
	var body map[string]any
	if err := json.Unmarshal([]byte(post.Body), &body); err != nil {
		t.Errorf("createUser body not valid JSON: %v\n%s", err, post.Body)
	}
	if body["email"] != "user@example.com" {
		t.Errorf("createUser email example = %v, want user@example.com", body["email"])
	}
	if _, ok := body["age"]; !ok {
		t.Errorf("createUser body missing age: %v", body)
	}

	// $ref body — known gap: cannot resolve, falls back to "{}".
	ref := find(t, reqs, "refBody")
	t.Logf("refBody body (=$ref, expect empty obj fallback): %q", ref.Body)
	if strings.TrimSpace(ref.Body) != "{}" {
		t.Errorf("refBody body = %q, want {} ($ref unresolved fallback)", ref.Body)
	}
}

// ─── Swagger 2.0, YAML ──────────────────────────────────────────────────
const oa2YAML = `
swagger: "2.0"
host: petstore.example.com
basePath: /api
schemes:
  - https
consumes:
  - application/json
produces:
  - application/json
paths:
  /pets:
    get:
      operationId: listPets
      summary: List all pets
    post:
      operationId: addPet
      parameters:
        - in: body
          name: pet
          schema:
            type: object
            properties:
              name:
                type: string
              tag:
                type: string
  /pets/{petId}:
    get:
      summary: Get a pet by ID
      parameters:
        - in: header
          name: X-Request-Id
          schema:
            type: string
            example: abc-123
`

func TestParseOA2YAML(t *testing.T) {
	reqs, err := ParseSwagger(oa2YAML)
	if err != nil {
		t.Fatalf("ParseSwagger: %v", err)
	}
	dump(t, reqs)

	if len(reqs) != 3 {
		t.Errorf("expected 3 requests, got %d", len(reqs))
	}

	// Base URL assembly: scheme://host + basePath
	list := find(t, reqs, "listPets")
	if list.URL != "https://petstore.example.com/api/pets" {
		t.Errorf("listPets URL = %q", list.URL)
	}

	// Body param -> generated JSON + Content-Type from consumes.
	add := find(t, reqs, "addPet")
	if !hasHeader(add.Headers, "Content-Type") {
		t.Errorf("addPet missing Content-Type: %v", add.Headers)
	}
	if !strings.Contains(add.Body, `"name"`) {
		t.Errorf("addPet body missing name field: %q", add.Body)
	}

	// Name falls back to summary; path param converted; header param picked up.
	byID := find(t, reqs, "Get a pet by ID")
	if byID.URL != "https://petstore.example.com/api/pets/{{petId}}" {
		t.Errorf("byID URL = %q", byID.URL)
	}
	if !hasHeader(byID.Headers, "X-Request-Id") {
		t.Errorf("byID missing X-Request-Id header: %v", byID.Headers)
	}
}

// ─── Error / edge cases ─────────────────────────────────────────────────
func TestParseErrors(t *testing.T) {
	cases := map[string]string{
		"empty":            "",
		"unknown version":  `{"foo":"bar"}`,
		"malformed json":   `{"openapi": "3.0.0", `,
	}
	for name, spec := range cases {
		if _, err := ParseSwagger(spec); err == nil {
			t.Errorf("%s: expected error, got nil", name)
		} else {
			t.Logf("%s -> %v", name, err)
		}
	}
}
