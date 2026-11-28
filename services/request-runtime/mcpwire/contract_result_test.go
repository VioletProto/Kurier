package mcpwire

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/VioletProto/Kurier/services/request-runtime/openapi"
)

const projectID = "01234567-89ab-4cde-8012-3456789abcde"
const executionID = "01234567-89ab-4cde-8012-3456789abcdf"

func TestStoredContractProjection(t *testing.T) {
	tests := []struct {
		target, storedStatus, lastStatus, code, state string
	}{
		{"cloud", "", "", "", "not_run"},
		{"local", "", "", "", "unsupported"},
		{"cloud", "passed", "passed", "", "passed"},
		{"cloud", "failed", "failed", "missing_required_property", "failed"},
		{"cloud", "not_evaluated", "not_evaluated", "sensitive_response", "unavailable"},
		{"cloud", "failed", "not_evaluated", "body_unavailable", "unavailable"},
	}
	for _, tc := range tests {
		var stored *openapi.Result
		if tc.storedStatus != "" {
			stored = &openapi.Result{SemanticsVersion: 1, Status: tc.storedStatus, Checks: []openapi.Check{
				{Kind: "status", Status: "passed"}, {Kind: "headers", Status: "passed"}, {Kind: "body", Status: tc.lastStatus, Code: tc.code},
			}}
		}
		result, err := NewContractResult(projectID, executionID, tc.target, stored)
		if err != nil || result.State != tc.state || result.StoredStatus != tc.storedStatus {
			t.Errorf("stored %q on %q projected as %q, %v", tc.storedStatus, tc.target, result.State, err)
			continue
		}
		raw := mustJSON(t, Envelope{Data: &Data{SchemaVersion: 1, Items: []json.RawMessage{}, ContractResult: &result}})
		if _, err := Decode(ContractResultTool, raw); err != nil {
			t.Errorf("could not decode %s", tc.state)
		}
		if _, err := Decode("get_execution_evidence", raw); err == nil {
			t.Fatal("stored result escaped the dedicated tool")
		}
		if stored == nil && (strings.Contains(string(raw), `"checks"`) || strings.Contains(string(raw), `"storedStatus"`)) {
			t.Fatal("unrecorded checks serialized")
		}
	}
}

func TestContractToolBoundaries(t *testing.T) {
	rawInput := `{"projectId":"` + projectID + `","executionId":"` + executionID + `"}`
	if _, err := Parse(ContractResultTool, []byte(rawInput)); err != nil {
		t.Fatal("valid locators rejected")
	}
	for _, raw := range []string{`{}`, `{"projectId":"` + projectID + `"}`, strings.Replace(rawInput, "}", `,"cursor":"unexpected"}`, 1), strings.Replace(rawInput, projectID, "foreign-input", 1)} {
		if _, err := Parse(ContractResultTool, []byte(raw)); err == nil {
			t.Fatal("invalid input accepted")
		}
	}
	base := `{"semanticsVersion":1,"projectId":"` + projectID + `","executionId":"` + executionID + `","state":"not_run"`
	for _, value := range []string{
		base + `,"storedStatus":"passed"}`,
		base + `,"checks":[]}`,
		base + `,"checks":null}`,
		base + `,"unexpected":"captured-value"}`,
		strings.Replace(base, "not_run", "passed", 1) + `,"storedStatus":"passed","checks":[]}`,
		strings.Replace(base, "not_run", "passed", 1) + `,"storedStatus":"passed","checks":[{"kind":"status","status":"passed"},{"kind":"headers","status":"passed"},{"kind":"body","status":"failed","code":"captured-value"}]}`,
	} {
		raw := []byte(`{"data":{"schemaVersion":1,"items":[],"nextCursor":null,"contractResult":` + value + `}}`)
		if _, err := Decode(ContractResultTool, raw); err == nil {
			t.Fatal("invalid contract projection accepted")
		}
	}
}
