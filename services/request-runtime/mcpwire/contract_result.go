package mcpwire

import (
	"encoding/json"
	"errors"

	runner "github.com/VioletProto/Kurier/services/request-runtime"
	"github.com/VioletProto/Kurier/services/request-runtime/openapi"
)

// ContractResult contains only locators and allowlisted validation classifications.
type ContractResult struct {
	ProjectID        string          `json:"projectId"`
	ExecutionID      string          `json:"executionId"`
	SemanticsVersion int             `json:"semanticsVersion"`
	State            string          `json:"state"`
	StoredStatus     string          `json:"storedStatus,omitempty"`
	Checks           []openapi.Check `json:"checks,omitempty"`
}

func NewContractResult(projectID, executionID, target string, stored *openapi.Result) (ContractResult, error) {
	var out ContractResult
	if !ValidID(projectID) || !ValidID(executionID) || (target != "cloud" && target != "local") {
		return out, errors.New("invalid contract result")
	}
	out = ContractResult{ProjectID: projectID, ExecutionID: executionID, SemanticsVersion: 1, State: "not_run"}
	if target == "local" {
		out.State = "unsupported"
	}
	if stored == nil {
		return out, nil
	}
	if target != "cloud" || !openapi.ValidResult(*stored) {
		return ContractResult{}, errors.New("invalid stored contract result")
	}
	out.StoredStatus = stored.Status
	out.Checks = stored.Checks
	out.State = checkState(stored.Checks)
	return out, nil
}

// A fail-closed stored status can be failed even when every check was unavailable.
func checkState(checks []openapi.Check) string {
	state := "passed"
	for _, check := range checks {
		switch check.Status {
		case "failed":
			return "failed"
		case "not_evaluated":
			state = "unavailable"
		}
	}
	return state
}

func (c *ContractResult) UnmarshalJSON(raw []byte) error {
	type plain ContractResult
	var value plain
	var fields map[string]json.RawMessage
	bad := errors.New("invalid contract result")
	if runner.StrictJSON(raw, &value) != nil || json.Unmarshal(raw, &fields) != nil ||
		!ValidID(value.ProjectID) || !ValidID(value.ExecutionID) || value.SemanticsVersion != 1 {
		return bad
	}
	for _, key := range []string{"projectId", "executionId", "semanticsVersion", "state"} {
		if fields[key] == nil {
			return bad
		}
	}
	switch value.State {
	case "not_run", "unsupported":
		if len(fields) != 4 {
			return bad
		}
	case "passed", "failed", "unavailable":
		stored := openapi.Result{SemanticsVersion: value.SemanticsVersion, Status: value.StoredStatus, Checks: value.Checks}
		if len(fields) != 6 || fields["storedStatus"] == nil || fields["checks"] == nil || !openapi.ValidResult(stored) || checkState(value.Checks) != value.State {
			return bad
		}
	default:
		return bad
	}
	*c = ContractResult(value)
	return nil
}
