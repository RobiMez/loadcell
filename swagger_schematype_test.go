package main

import (
	"strings"
	"testing"
)

// OpenAPI 3.1 writes nullable fields as a list of types.
func TestParseNullableTypeList(t *testing.T) {
	specs := map[string]string{
		"json": `{"openapi":"3.1.0","paths":{"/a":{"post":{"requestBody":{"content":{"application/json":{"schema":{"type":"object","properties":{"email":{"type":["null","string"],"format":"email"}}}}}}}}}}`,
		"yaml": `
openapi: 3.1.0
paths:
  /a:
    post:
      requestBody:
        content:
          application/json:
            schema:
              type: object
              properties:
                email:
                  type: ["null", string]
                  format: email
`,
	}
	for name, spec := range specs {
		reqs, err := ParseSwagger(spec)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if len(reqs) != 1 || !strings.Contains(reqs[0].Body, "user@example.com") {
			t.Errorf("%s: got %+v", name, reqs)
		}
	}
}
