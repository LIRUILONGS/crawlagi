package tools

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"crawlagi/pkg/graph/model"
)

func boolPtr(b bool) *Bool {
	v := Bool(b)
	return &v
}

func int64Ptr(i int64) *Int64 {
	v := Int64(i)
	return &v
}

// Decodes whole action structs, so each lenient type is proven wired to the field a model fills.
func TestArgs_AcceptsTheSerialisationSlipsModelsMake(t *testing.T) {
	t.Parallel()

	const doubleEncodedQuestions = `"[\"SCCM MECM CM_P01 database SC_NAA Network Access Account credentials extraction\", \"SCCM ClientKeyData RSA private keys mTLS bypass MECM\"]"`
	decodedQuestions := Strings{
		"SCCM MECM CM_P01 database SC_NAA Network Access Account credentials extraction",
		"SCCM ClientKeyData RSA private keys mTLS bypass MECM",
	}

	tests := []struct {
		name string
		args string
		into any
		want any
	}{
		{
			name: "file action and path wrapped in an extra pair of quotes",
			args: `{"action": "\"write_file\"", "path": "\"/home/evidence/inject.py\"", "content": "print(1)", "message": "m"}`,
			into: &FileAction{},
			want: &FileAction{Action: WriteFile, Path: "/home/evidence/inject.py", Content: "print(1)", Message: "m"},
		},
		{
			name: "read_file action wrapped in an extra pair of quotes",
			args: `{"action": "\"read_file\"", "path": "/home/evidence/inject.py", "message": "m"}`,
			into: &FileAction{},
			want: &FileAction{Action: ReadFile, Path: "/home/evidence/inject.py", Message: "m"},
		},
		{
			name: "browser action wrapped in an extra pair of quotes",
			args: `{"url": "http://10.0.0.5/", "action": "\"markdown\"", "message": "m"}`,
			into: &Browser{},
			want: &Browser{Url: "http://10.0.0.5/", Action: Markdown, Message: "m"},
		},
		{
			name: "subtask operation wrapped in an extra pair of quotes",
			args: `{"op": "\"add\"", "title": "t", "description": "d"}`,
			into: &SubtaskOperation{},
			want: &SubtaskOperation{Op: SubtaskOpAdd, Title: "t", Description: "d"},
		},
		{
			name: "flow status detail wrapped in an extra pair of quotes",
			args: `{"detail": "\"summary\"", "message": "m"}`,
			into: &GetFlowStatusAction{},
			want: &GetFlowStatusAction{Detail: FlowStatusDetailSummary, Message: "m"},
		},
		{
			name: "terminal timeout sent as an empty string",
			args: `{"input": "curl -s http://example.com/", "cwd": "/", "detach": false, "message": "test", "timeout": ""}`,
			into: &TerminalAction{},
			want: &TerminalAction{Input: "curl -s http://example.com/", Cwd: "/", Message: "test"},
		},
		{
			name: "terminal detach and timeout sent as strings",
			args: `{"input": "nmap -sV 10.0.0.5", "cwd": "/work", "detach": "true", "timeout": "30", "message": "m"}`,
			into: &TerminalAction{},
			want: &TerminalAction{Input: "nmap -sV 10.0.0.5", Cwd: "/work", Detach: true, Timeout: 30, Message: "m"},
		},
		{
			name: "search_in_memory questions as a real array",
			args: `{"questions": ["q1", "q2"], "message": "m"}`,
			into: &SearchInMemoryAction{},
			want: &SearchInMemoryAction{Questions: Strings{"q1", "q2"}, Message: "m"},
		},
		{
			name: "search_in_memory questions double-encoded",
			args: `{"max_results": 10, "message": "m", "questions": ` + doubleEncodedQuestions + `}`,
			into: &SearchInMemoryAction{},
			want: &SearchInMemoryAction{Questions: decodedQuestions, Message: "m"},
		},
		{
			name: "search_guide questions as a real array",
			args: `{"questions": ["q1", "q2"], "type": "install", "message": "m"}`,
			into: &SearchGuideAction{},
			want: &SearchGuideAction{Questions: Strings{"q1", "q2"}, Type: GuideType(model.KnowledgeGuideTypeInstall), Message: "m"},
		},
		{
			name: "search_guide questions double-encoded",
			args: `{"questions": ` + doubleEncodedQuestions + `, "type": "collection", "message": "m"}`,
			into: &SearchGuideAction{},
			want: &SearchGuideAction{Questions: decodedQuestions, Type: GuideType(model.KnowledgeGuideTypeCollection), Message: "m"},
		},
		{
			name: "search_answer questions as a real array",
			args: `{"questions": ["q1", "q2"], "type": "tool", "message": "m"}`,
			into: &SearchAnswerAction{},
			want: &SearchAnswerAction{Questions: Strings{"q1", "q2"}, Type: AnswerType(model.KnowledgeAnswerTypeTool), Message: "m"},
		},
		{
			name: "search_answer questions double-encoded",
			args: `{"questions": ` + doubleEncodedQuestions + `, "type": "finding", "message": "m"}`,
			into: &SearchAnswerAction{},
			want: &SearchAnswerAction{Questions: decodedQuestions, Type: AnswerType(model.KnowledgeAnswerTypeFinding), Message: "m"},
		},
		{
			name: "search_code questions as a real array",
			args: `{"questions": ["q1", "q2"], "lang": "python", "message": "m"}`,
			into: &SearchCodeAction{},
			want: &SearchCodeAction{Questions: Strings{"q1", "q2"}, Lang: "python", Message: "m"},
		},
		{
			name: "search_code questions double-encoded",
			args: `{"questions": ` + doubleEncodedQuestions + `, "lang": "bash", "message": "m"}`,
			into: &SearchCodeAction{},
			want: &SearchCodeAction{Questions: decodedQuestions, Lang: "bash", Message: "m"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if err := json.Unmarshal([]byte(tt.args), tt.into); err != nil {
				t.Fatalf("the arguments were refused: %v", err)
			}
			if !reflect.DeepEqual(tt.into, tt.want) {
				t.Errorf("decoded %+v, want %+v", tt.into, tt.want)
			}
		})
	}
}

// Recovered only when the message field is empty and nothing but whitespace separates the two tags.
func TestArgs_SplitLeakedMessage_RecoversAMessageWrittenBehindAFieldBoundary(t *testing.T) {
	results := []struct {
		name   string
		decode func(args []byte) (result, message string, err error)
	}{
		{"done", func(args []byte) (string, string, error) {
			var v Done
			err := json.Unmarshal(args, &v)
			return v.Result, v.Message, err
		}},
		{"task result", func(args []byte) (string, string, error) {
			var v TaskResult
			err := json.Unmarshal(args, &v)
			return v.Result, v.Message, err
		}},
		{"search result", func(args []byte) (string, string, error) {
			var v SearchResult
			err := json.Unmarshal(args, &v)
			return v.Result, v.Message, err
		}},
	}

	tests := map[string]struct {
		args        string
		wantResult  string
		wantMessage string
		wantErr     bool
	}{
		"the model closed the result and opened the message inside it": {
			args:        `{"success": true, "result": "The scan finished.\n</parameter>\n<parameter name=\"message\">\n  Scan done, two ports open.\n", "message": ""}`,
			wantResult:  "The scan finished.",
			wantMessage: "Scan done, two ports open.",
		},
		"the result quotes a closing tag with text before a message tag": {
			args:        `{"success": true, "result": "Body: </parameter> then <parameter name=\"message\">hi", "message": ""}`,
			wantResult:  "Body: </parameter> then <parameter name=\"message\">hi",
			wantMessage: "",
		},
		"the model sent both fields": {
			args:        `{"success": true, "result": "The scan finished.\n</parameter>\n<parameter name=\"message\">stray", "message": "Scan done."}`,
			wantResult:  "The scan finished.\n</parameter>\n<parameter name=\"message\">stray",
			wantMessage: "Scan done.",
		},
		"the result quotes the markup of a scanned target": {
			args:        `{"success": true, "result": "The page contains <parameter name=\"message\">hello</parameter> in its body.", "message": ""}`,
			wantResult:  "The page contains <parameter name=\"message\">hello</parameter> in its body.",
			wantMessage: "",
		},
		"the result carries no markup": {
			args:        `{"success": true, "result": "The scan finished.", "message": "Scan done."}`,
			wantResult:  "The scan finished.",
			wantMessage: "Scan done.",
		},
		"the model sent no message and no markup": {
			args:        `{"success": true, "result": "The scan finished.", "message": ""}`,
			wantResult:  "The scan finished.",
			wantMessage: "",
		},
		"a wrongly typed field is refused, not decoded half-empty": {
			args:    `{"success": true, "result": 5, "message": ""}`,
			wantErr: true,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			for _, r := range results {
				result, message, err := r.decode([]byte(tc.args))
				if tc.wantErr {
					if err == nil {
						t.Errorf("%s: decoded result %q, want a refusal", r.name, result)
					}
					continue
				}
				if err != nil {
					t.Fatalf("unmarshal %s: %v", r.name, err)
				}
				if result != tc.wantResult {
					t.Errorf("%s result = %q, want %q", r.name, result, tc.wantResult)
				}
				if message != tc.wantMessage {
					t.Errorf("%s message = %q, want %q", r.name, message, tc.wantMessage)
				}
			}
		})
	}
}

func TestArgs_SubtaskPatch_NamesTheOperationItRefusesAndWhy(t *testing.T) {
	t.Parallel()

	id := int64(1)

	tests := []struct {
		name    string
		ops     []SubtaskOperation
		wantErr string
	}{
		{
			name: "valid add operation",
			ops:  []SubtaskOperation{{Op: SubtaskOpAdd, Title: "t", Description: "d"}},
		},
		{
			name:    "add missing title",
			ops:     []SubtaskOperation{{Op: SubtaskOpAdd, Description: "d"}},
			wantErr: "operation 0: add requires title",
		},
		{
			name:    "add missing description",
			ops:     []SubtaskOperation{{Op: SubtaskOpAdd, Title: "t"}},
			wantErr: "operation 0: add requires description",
		},
		{
			name: "remove with id",
			ops:  []SubtaskOperation{{Op: SubtaskOpRemove, ID: &id}},
		},
		{
			name:    "remove without id",
			ops:     []SubtaskOperation{{Op: SubtaskOpRemove}},
			wantErr: "operation 0: remove requires id",
		},
		{
			name: "modify with id and title",
			ops:  []SubtaskOperation{{Op: SubtaskOpModify, ID: &id, Title: "new title"}},
		},
		{
			name: "modify with id and only a description",
			ops:  []SubtaskOperation{{Op: SubtaskOpModify, ID: &id, Description: "new description"}},
		},
		{
			name:    "modify without id",
			ops:     []SubtaskOperation{{Op: SubtaskOpModify, Title: "t"}},
			wantErr: "operation 0: modify requires id",
		},
		{
			name:    "modify without title or description",
			ops:     []SubtaskOperation{{Op: SubtaskOpModify, ID: &id}},
			wantErr: "operation 0: modify requires at least title or description",
		},
		{
			name: "reorder with id",
			ops:  []SubtaskOperation{{Op: SubtaskOpReorder, ID: &id}},
		},
		{
			name:    "reorder without id",
			ops:     []SubtaskOperation{{Op: SubtaskOpReorder}},
			wantErr: "operation 0: reorder requires id",
		},
		{
			name:    "unknown operation type",
			ops:     []SubtaskOperation{{Op: "unknown"}},
			wantErr: `operation 0: unknown operation type "unknown"`,
		},
		{
			name: "empty operations list is valid",
			ops:  []SubtaskOperation{},
		},
		{
			name: "the failing operation is named by its position",
			ops: []SubtaskOperation{
				{Op: SubtaskOpAdd, Title: "t", Description: "d"},
				{Op: SubtaskOpRemove},
			},
			wantErr: "operation 1: remove requires id",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := SubtaskPatch{Operations: tt.ops}.Validate()
			if tt.wantErr == "" {
				if err != nil {
					t.Errorf("Validate() = %v, want nil", err)
				}
				return
			}
			if err == nil || err.Error() != tt.wantErr {
				t.Errorf("Validate() = %v, want %q", err, tt.wantErr)
			}
		})
	}
}

func TestArgs_SubtaskInfos_AcceptsADoubleEncodedList(t *testing.T) {
	t.Parallel()

	want := SubtaskList{
		Subtasks: SubtaskInfos{{Title: "recon", Description: "map the surface"}},
		Message:  "planned",
	}

	tests := []struct {
		name string
		args string
	}{
		{
			name: "a plan double-encoded as a string",
			args: `{"subtasks":"[{\"title\":\"recon\",\"description\":\"map the surface\"}]","message":"planned"}`,
		},
		{
			name: "a plain array",
			args: `{"subtasks":[{"title":"recon","description":"map the surface"}],"message":"planned"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var got SubtaskList
			if err := json.Unmarshal([]byte(tt.args), &got); err != nil {
				t.Fatalf("the plan was refused: %v", err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("decoded %+v, want %+v", got, want)
			}
		})
	}
}

func TestArgs_SubtaskInfos_RefusesWhatItCannotRecover(t *testing.T) {
	t.Parallel()

	for _, tt := range argsListRefusals("subtasks", `[{"title": 5}]`, "SubtaskInfo", "title") {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var infos SubtaskInfos
			err := json.Unmarshal([]byte(tt.args), &infos)
			tt.check(t, err)
		})
	}
}

func TestArgs_SubtaskOperations_AcceptsADoubleEncodedList(t *testing.T) {
	t.Parallel()

	seven := int64(7)

	tests := []struct {
		name string
		args string
		want SubtaskPatch
	}{
		{
			name: "a batch double-encoded as a string",
			args: `{"operations":"[{\"op\":\"add\",\"title\":\"scan\",\"description\":\"run nmap\"}]","message":"one step"}`,
			want: SubtaskPatch{
				Operations: SubtaskOperations{{Op: SubtaskOpAdd, Title: "scan", Description: "run nmap"}},
				Message:    "one step",
			},
		},
		{
			name: "a plain array",
			args: `{"operations":[{"op":"remove","id":7}],"message":"drop it"}`,
			want: SubtaskPatch{Operations: SubtaskOperations{{Op: SubtaskOpRemove, ID: &seven}}, Message: "drop it"},
		},
		{
			name: "an empty array",
			args: `{"operations":[],"message":"nothing to change"}`,
			want: SubtaskPatch{Operations: SubtaskOperations{}, Message: "nothing to change"},
		},
		{
			name: "an empty array double-encoded",
			args: `{"operations":"[]","message":"nothing to change"}`,
			want: SubtaskPatch{Operations: SubtaskOperations{}, Message: "nothing to change"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var got SubtaskPatch
			if err := json.Unmarshal([]byte(tt.args), &got); err != nil {
				t.Fatalf("the patch was refused: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("decoded %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestArgs_SubtaskOperations_RefusesWhatItCannotRecover(t *testing.T) {
	t.Parallel()

	tests := append(
		argsListRefusals("operations", `[{"op":"modify","id":"7"}]`, "SubtaskOperation", "id"),
		argsListRefusal{
			name: "a scalar",
			args: `42`,
			want: []string{"cannot unmarshal number"},
		},
	)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var ops SubtaskOperations
			err := json.Unmarshal([]byte(tt.args), &ops)
			tt.check(t, err)
		})
	}
}

// argsListRefusal is a payload a lenient subtask list must refuse, and the words its refusal must carry.
type argsListRefusal struct {
	name    string
	args    string
	wrapper string // the field a DoubleEncodedListError must name; empty when none may be returned
	want    []string
}

// Shared by SubtaskInfos and SubtaskOperations; badElement's one element has a mistyped elementField.
func argsListRefusals(field, badElement, elementType, elementField string) []argsListRefusal {
	return []argsListRefusal{
		{
			name:    "a wrapper whose contents do not parse",
			args:    `"[{\"title\": broken"`,
			wrapper: field,
			want:    []string{field, "arrived as a string containing JSON"},
		},
		{
			// A real array keeps the ordinary decode error; the wrapper is only a fallback.
			name: "an array with a badly typed element",
			args: badElement,
			want: []string{elementType, elementField},
		},
		{
			// The escape repair must not reach for this: a spurious quote after an
			// unquoted number is a wrong argument, and guessing at it would invent data.
			name:    "a stray quote after a numeric id",
			args:    `"[{\"op\": \"modify\", \"id\":7\", \"title\": \"x\"}]"`,
			wrapper: field,
			want:    []string{field, "arrived as a string containing JSON"},
		},
		{
			// Anthropic markup emitted inside the value: nothing in it is a list,
			// so the refusal must ask for the right shape, not report a parse error.
			name: "the model's own tool-call markup",
			args: `"<parameter name=\"title\">Map the login endpoint"`,
			want: []string{field, "tool-call markup", "JSON array of objects"},
		},
		{
			// A null would decode to an empty list, masking a required field left out.
			name: "null",
			args: `null`,
			want: []string{field, "expected a JSON array", "null"},
		},
		{
			name: "a quoted null",
			args: `"null"`,
			want: []string{field, "expected a JSON array", "null"},
		},
	}
}

func (r argsListRefusal) check(t *testing.T, err error) {
	t.Helper()

	if err == nil {
		t.Fatal("the payload was accepted, want a refusal")
	}

	var wrapped *DoubleEncodedListError
	isWrapped := errors.As(err, &wrapped)
	switch {
	case r.wrapper == "" && isWrapped:
		t.Errorf("refusal %q is a DoubleEncodedListError, want the ordinary decode error", err)
	case r.wrapper != "" && !isWrapped:
		t.Fatalf("refusal %q is not a DoubleEncodedListError", err)
	case r.wrapper != "":
		if wrapped.Field != r.wrapper {
			t.Errorf("the refusal names %q, want %q", wrapped.Field, r.wrapper)
		}
		if wrapped.Unwrap() == nil {
			t.Error("the parse failure must stay reachable for the log")
		}
	}

	for _, want := range r.want {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("refusal %q does not mention %q", err, want)
		}
	}
}

func TestArgs_LenientListsStillAdvertiseAnArray(t *testing.T) {
	t.Parallel()

	ce := &customExecutor{}
	for _, tc := range []struct{ tool, field string }{
		{"subtask_list", "subtasks"},
		{"subtask_patch", "operations"},
		{"patch_flow_subtasks", "operations"},
	} {
		sch, err := ce.GetToolSchema(tc.tool)
		if err != nil {
			t.Fatalf("%s: %v", tc.tool, err)
		}
		blob, err := json.Marshal(sch)
		if err != nil {
			t.Fatalf("%s: %v", tc.tool, err)
		}

		var doc map[string]any
		if err := json.Unmarshal(blob, &doc); err != nil {
			t.Fatalf("%s: %v", tc.tool, err)
		}
		props, _ := doc["properties"].(map[string]any)
		field, _ := props[tc.field].(map[string]any)
		if field == nil {
			t.Fatalf("%s: no %s in the schema", tc.tool, tc.field)
		}
		if field["type"] != "array" {
			t.Errorf("%s.%s must stay an array, got %v", tc.tool, tc.field, field["type"])
		}
		if field["items"] == nil {
			t.Errorf("%s.%s lost its item schema", tc.tool, tc.field)
		}
	}
}

func TestArgs_Bool_AcceptsAQuotedOrPaddedBoolean(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		want    Bool
		wantErr bool
	}{
		{name: "bare true", input: `true`, want: true},
		{name: "bare false", input: `false`, want: false},
		{name: "quoted true", input: `"true"`, want: true},
		{name: "quoted false", input: `"false"`, want: false},
		{name: "upper TRUE", input: `"TRUE"`, want: true},
		{name: "upper FALSE", input: `"FALSE"`, want: false},
		{name: "mixed case True", input: `"True"`, want: true},
		{name: "mixed case False", input: `"False"`, want: false},
		{name: "single-quoted true", input: `"'true'"`, want: true},
		{name: "single-quoted false", input: `"'false'"`, want: false},
		{name: "whitespace padded true", input: `" true "`, want: true},
		{name: "whitespace padded false", input: `" false "`, want: false},
		{name: "tab and newline around bare true", input: "\n\ttrue\t\n", want: true},
		{name: "carriage return around bare true", input: "\rtrue\r", want: true},
		{name: "escaped whitespace string true should fail", input: `"\\ttrue\\n"`, wantErr: true},
		{name: "null literal", input: `null`, wantErr: true},
		{name: "invalid yes", input: `"yes"`, wantErr: true},
		{name: "invalid 1", input: `"1"`, wantErr: true},
		{name: "invalid 0", input: `"0"`, wantErr: true},
		{name: "empty string", input: `""`, wantErr: true},
		{name: "invalid word", input: `"maybe"`, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var b Bool
			err := b.UnmarshalJSON([]byte(tt.input))
			if (err != nil) != tt.wantErr {
				t.Errorf("UnmarshalJSON(%s) error = %v, wantErr %v", tt.input, err, tt.wantErr)
				return
			}
			if !tt.wantErr && b != tt.want {
				t.Errorf("UnmarshalJSON(%s) = %v, want %v", tt.input, b, tt.want)
			}
		})
	}
}

func TestArgs_Bool_ReportsItsValueAndToleratesANilPointer(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		b          *Bool
		wantJSON   string
		wantBool   bool
		wantString string
	}{
		{name: "true value", b: boolPtr(true), wantJSON: "true", wantBool: true, wantString: "true"},
		{name: "false value", b: boolPtr(false), wantJSON: "false", wantBool: false, wantString: "false"},
		{name: "nil pointer", b: nil, wantJSON: "false", wantBool: false, wantString: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			data, err := tt.b.MarshalJSON()
			if err != nil {
				t.Fatalf("MarshalJSON() unexpected error: %v", err)
			}
			if string(data) != tt.wantJSON {
				t.Errorf("MarshalJSON() = %s, want %s", data, tt.wantJSON)
			}
			if got := tt.b.Bool(); got != tt.wantBool {
				t.Errorf("Bool() = %v, want %v", got, tt.wantBool)
			}
			if got := tt.b.String(); got != tt.wantString {
				t.Errorf("String() = %q, want %q", got, tt.wantString)
			}

			var back Bool
			if err := back.UnmarshalJSON(data); err != nil || bool(back) != tt.wantBool {
				t.Errorf("%s decoded back as %v (error %v), want %v", data, back, err, tt.wantBool)
			}
		})
	}
}

func TestArgs_Int64_AcceptsAQuotedOrPaddedInteger(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		want    Int64
		wantErr bool
	}{
		{name: "bare positive", input: `42`, want: 42},
		{name: "bare negative", input: `-7`, want: -7},
		{name: "bare zero", input: `0`, want: 0},
		{name: "quoted positive", input: `"123"`, want: 123},
		{name: "quoted negative", input: `"-456"`, want: -456},
		{name: "quoted zero", input: `"0"`, want: 0},
		{name: "single-quoted positive", input: `"'789'"`, want: 789},
		{name: "single-quoted negative", input: `"'-5'"`, want: -5},
		{name: "whitespace padded", input: `" 100 "`, want: 100},
		{name: "tab around bare value", input: "\t99\t", want: 99},
		{name: "newline around bare value", input: "\n50\n", want: 50},
		{name: "escaped whitespace string int should fail", input: `"\\n50\\n"`, wantErr: true},
		{name: "max int64", input: `"9223372036854775807"`, want: Int64(9223372036854775807)},
		{name: "min int64", input: `"-9223372036854775808"`, want: Int64(-9223372036854775808)},
		{name: "null literal", input: `null`, wantErr: true},
		{name: "overflow int64", input: `"9223372036854775808"`, wantErr: true},
		{name: "underflow int64", input: `"-9223372036854775809"`, wantErr: true},
		{name: "invalid string", input: `"abc"`, wantErr: true},
		{name: "invalid float", input: `"1.5"`, wantErr: true},
		{name: "empty string treated as 0", input: `""`, want: 0},
		{name: "bool string", input: `"true"`, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var i Int64
			err := i.UnmarshalJSON([]byte(tt.input))
			if (err != nil) != tt.wantErr {
				t.Errorf("UnmarshalJSON(%s) error = %v, wantErr %v", tt.input, err, tt.wantErr)
				return
			}
			if !tt.wantErr && i != tt.want {
				t.Errorf("UnmarshalJSON(%s) = %v, want %v", tt.input, i, tt.want)
			}
		})
	}
}

func TestArgs_Int64_ReportsItsValueAndToleratesANilPointer(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		i          *Int64
		wantJSON   string
		wantInt    int
		wantInt64  int64
		wantPtr    bool // PtrInt64 returns non-nil
		wantString string
	}{
		{name: "positive value", i: int64Ptr(42), wantJSON: "42", wantInt: 42, wantInt64: 42, wantPtr: true, wantString: "42"},
		{name: "negative value", i: int64Ptr(-7), wantJSON: "-7", wantInt: -7, wantInt64: -7, wantPtr: true, wantString: "-7"},
		{name: "zero value", i: int64Ptr(0), wantJSON: "0", wantInt: 0, wantInt64: 0, wantPtr: true, wantString: "0"},
		{name: "nil pointer", i: nil, wantJSON: "0", wantInt: 0, wantInt64: 0, wantPtr: false, wantString: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			data, err := tt.i.MarshalJSON()
			if err != nil {
				t.Fatalf("MarshalJSON() unexpected error: %v", err)
			}
			if string(data) != tt.wantJSON {
				t.Errorf("MarshalJSON() = %s, want %s", data, tt.wantJSON)
			}
			if got := tt.i.Int(); got != tt.wantInt {
				t.Errorf("Int() = %v, want %v", got, tt.wantInt)
			}
			if got := tt.i.Int64(); got != tt.wantInt64 {
				t.Errorf("Int64() = %v, want %v", got, tt.wantInt64)
			}
			switch got := tt.i.PtrInt64(); {
			case !tt.wantPtr && got != nil:
				t.Errorf("PtrInt64() = %v, want nil", *got)
			case tt.wantPtr && got == nil:
				t.Error("PtrInt64() = nil, want non-nil")
			case tt.wantPtr && *got != tt.wantInt64:
				t.Errorf("PtrInt64() = %v, want %v", *got, tt.wantInt64)
			}
			if got := tt.i.String(); got != tt.wantString {
				t.Errorf("String() = %q, want %q", got, tt.wantString)
			}

			var back Int64
			if err := back.UnmarshalJSON(data); err != nil || int64(back) != tt.wantInt64 {
				t.Errorf("%s decoded back as %v (error %v), want %v", data, back, err, tt.wantInt64)
			}
		})
	}
}

func TestArgs_String_UnwrapsRedundantQuotes(t *testing.T) {
	t.Parallel()

	// Raw literals keep Go escape processing apart from the JSON escaping under test.
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{name: "plain string", input: `"write_file"`, want: "write_file"},
		{name: "empty string", input: `""`, want: ""},
		{
			name:  "single extra-quoted",
			input: `"\"write_file\""`,
			want:  "write_file",
		},
		{
			name:  "single extra-quoted with whitespace",
			input: `"  \"read_file\"  "`,
			want:  "read_file",
		},
		{
			name:  "two extra pairs of quotes",
			input: `"\"\"markdown\"\""`,
			want:  "markdown",
		},
		{
			name:  "three extra pairs of quotes",
			input: `"\"\"\"markdown\"\"\""`,
			want:  "markdown",
		},
		{name: "number is an error", input: `42`, wantErr: true},
		{name: "null is an error", input: `null`, wantErr: true},
		{name: "bool is an error", input: `true`, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var s String
			err := s.UnmarshalJSON([]byte(tt.input))
			if (err != nil) != tt.wantErr {
				t.Errorf("UnmarshalJSON(%s) error = %v, wantErr %v", tt.input, err, tt.wantErr)
				return
			}
			if !tt.wantErr && string(s) != tt.want {
				t.Errorf("UnmarshalJSON(%s) = %q, want %q", tt.input, string(s), tt.want)
			}
		})
	}
}

func TestArgs_String_MarshalsAndPrintsTheBareValue(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		s          String
		wantJSON   string
		wantString string
	}{
		{name: "plain value", s: String("write_file"), wantJSON: `"write_file"`, wantString: "write_file"},
		{name: "empty value", s: String(""), wantJSON: `""`, wantString: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			data, err := tt.s.MarshalJSON()
			if err != nil {
				t.Fatalf("MarshalJSON() unexpected error: %v", err)
			}
			if string(data) != tt.wantJSON {
				t.Errorf("MarshalJSON() = %s, want %s", data, tt.wantJSON)
			}

			var stringer fmt.Stringer = tt.s
			if got := stringer.String(); got != tt.wantString {
				t.Errorf("String() = %q, want %q", got, tt.wantString)
			}

			var back String
			if err := back.UnmarshalJSON(data); err != nil || string(back) != tt.wantString {
				t.Errorf("%s decoded back as %q (error %v), want %q", data, back, err, tt.wantString)
			}
		})
	}
}

func TestArgs_Strings_RecoversAListSentAsAString(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		want    []string
		wantErr bool
	}{
		{
			name:  "real array of strings",
			input: `["query1", "query2"]`,
			want:  []string{"query1", "query2"},
		},
		{
			name:  "real array single element",
			input: `["only one"]`,
			want:  []string{"only one"},
		},
		{
			name:  "empty array",
			input: `[]`,
			want:  []string{},
		},
		{
			name:  "double-encoded array",
			input: `"[\"SCCM MECM CM_P01\", \"ClientKeyData RSA private keys\"]"`,
			want:  []string{"SCCM MECM CM_P01", "ClientKeyData RSA private keys"},
		},
		{
			name:  "double-encoded single-element array",
			input: `"[\"only one\"]"`,
			want:  []string{"only one"},
		},
		{
			name:  "bare string falls back to a single trimmed element",
			input: `"  just a plain question, not JSON at all\n"`,
			want:  []string{"just a plain question, not JSON at all"},
		},
		{
			name:    "empty bare string is an error",
			input:   `""`,
			wantErr: true,
		},
		{
			name:    "whitespace-only bare string is an error",
			input:   `"  \t "`,
			wantErr: true,
		},
		{
			name:    "null literal is an error",
			input:   `null`,
			wantErr: true,
		},
		{
			name:    "array of non-strings is an error",
			input:   `[1, 2, 3]`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var s Strings
			err := s.UnmarshalJSON([]byte(tt.input))
			if (err != nil) != tt.wantErr {
				t.Errorf("UnmarshalJSON(%s) error = %v, wantErr %v", tt.input, err, tt.wantErr)
				return
			}
			if tt.wantErr {
				return
			}
			if len(s) != len(tt.want) {
				t.Fatalf("UnmarshalJSON(%s) = %v, want %v", tt.input, []string(s), tt.want)
			}
			for i := range tt.want {
				if s[i] != tt.want[i] {
					t.Errorf("UnmarshalJSON(%s)[%d] = %q, want %q", tt.input, i, s[i], tt.want[i])
				}
			}
		})
	}
}

func TestArgs_Strings_MarshalsANilListAsEmpty(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		s    Strings
		want string
	}{
		{name: "multiple elements", s: Strings{"a", "b"}, want: `["a","b"]`},
		{name: "single element", s: Strings{"only"}, want: `["only"]`},
		{name: "empty slice", s: Strings{}, want: "[]"},
		{name: "nil slice", s: nil, want: "[]"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			data, err := tt.s.MarshalJSON()
			if err != nil {
				t.Fatalf("MarshalJSON() unexpected error: %v", err)
			}
			if string(data) != tt.want {
				t.Errorf("MarshalJSON() = %s, want %s", data, tt.want)
			}

			var back Strings
			if err := back.UnmarshalJSON(data); err != nil {
				t.Fatalf("%s did not decode back: %v", data, err)
			}
			if len(back) != len(tt.s) {
				t.Fatalf("%s decoded back as %v, want %v", data, []string(back), []string(tt.s))
			}
			for i := range tt.s {
				if back[i] != tt.s[i] {
					t.Errorf("%s decoded back as %v, want %v", data, []string(back), []string(tt.s))
				}
			}
		})
	}
}

// A type the model spelled differently must land on the enum value a search filters on.
func TestArgs_GuideType_KeepsTheDocumentFindable(t *testing.T) {
	tests := []struct {
		name    string
		arg     string
		want    model.KnowledgeGuideType
		wantErr bool
	}{
		{name: "already canonical", arg: `"install"`, want: model.KnowledgeGuideTypeInstall},
		{name: "the model shouted it", arg: `"Install"`, want: model.KnowledgeGuideTypeInstall},
		{name: "padded", arg: `"  use  "`, want: model.KnowledgeGuideTypeUse},
		{name: "wrapped in an extra pair of quotes", arg: `"\"Install\""`, want: model.KnowledgeGuideTypeInstall},
		{name: "outside the enum", arg: `"sorcery"`, want: model.KnowledgeGuideTypeOther},
		{name: "empty", arg: `""`, want: model.KnowledgeGuideTypeOther},
		// A null is a required field left out, not a type to file under "other".
		{name: "null", arg: `null`, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var action SearchGuideAction
			err := json.Unmarshal([]byte(`{"questions":["q"],"type":`+tc.arg+`,"message":"m"}`), &action)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("the arguments were accepted with type %q, want a refusal", action.Type)
				}
				return
			}
			if err != nil {
				t.Fatalf("the model's arguments did not parse: %v", err)
			}

			got := model.KnowledgeGuideType(action.Type)
			if got != tc.want {
				t.Errorf("stored and searched as %q, so a search for %q would miss it; wanted %q", got, tc.want, tc.want)
			}
			if !got.IsValid() {
				t.Errorf("%q is not a member of the enum, so no other door accepts it", got)
			}
		})
	}
}

// Composes both doors; CanonicalCodeLang's own classes are pinned in pkg/database/knowledge/limits.
func TestArgs_CodeLang_IsTheSameAtTheStoreAndTheSearchDoor(t *testing.T) {
	tests := []struct {
		name    string
		arg     string
		want    CodeLang
		wantErr bool
	}{
		{
			name: "a name carrying statement punctuation and a quote",
			arg:  `"  Objective-C'; DROP TABLE docs;--  "`,
			want: "Objective-C DROP TABLE docs--",
		},
		{name: "null is refused at both doors", arg: `null`, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var (
				search SearchCodeAction
				store  StoreCodeAction
			)
			searchErr := json.Unmarshal([]byte(`{"questions":["how to scan"],"lang":`+tc.arg+`,"message":"m"}`), &search)
			storeErr := json.Unmarshal([]byte(`{"lang":`+tc.arg+`}`), &store)
			if tc.wantErr {
				if searchErr == nil || storeErr == nil {
					t.Fatalf("search error %v, store error %v; want both doors to refuse", searchErr, storeErr)
				}
				return
			}
			if searchErr != nil || storeErr != nil {
				t.Fatalf("search error %v, store error %v", searchErr, storeErr)
			}

			if search.Lang != store.Lang {
				t.Fatalf("store wrote lang %q while search filters on %q, so the document is unreachable",
					store.Lang, search.Lang)
			}
			if search.Lang != tc.want {
				t.Errorf("lang canonicalized to %q, want %q", search.Lang, tc.want)
			}
			if strings.ContainsRune(search.Lang.String(), '\'') {
				t.Errorf("lang reaches the filter as %q, still carrying a quote", search.Lang)
			}
		})
	}
}

func TestArgs_AnswerType_KeepsTheDocumentFindable(t *testing.T) {
	tests := []struct {
		name    string
		arg     string
		want    model.KnowledgeAnswerType
		wantErr bool
	}{
		{name: "already canonical", arg: `"finding"`, want: model.KnowledgeAnswerTypeFinding},
		{name: "the model shouted it", arg: `"Finding"`, want: model.KnowledgeAnswerTypeFinding},
		{name: "padded", arg: `" tool "`, want: model.KnowledgeAnswerTypeTool},
		{name: "wrapped in an extra pair of quotes", arg: `"\"Tool\""`, want: model.KnowledgeAnswerTypeTool},
		{name: "outside the enum", arg: `"sorcery"`, want: model.KnowledgeAnswerTypeOther},
		{name: "empty", arg: `""`, want: model.KnowledgeAnswerTypeOther},
		{name: "null", arg: `null`, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var action SearchAnswerAction
			err := json.Unmarshal([]byte(`{"questions":["q"],"type":`+tc.arg+`,"message":"m"}`), &action)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("the arguments were accepted with type %q, want a refusal", action.Type)
				}
				return
			}
			if err != nil {
				t.Fatalf("the model's arguments did not parse: %v", err)
			}

			got := model.KnowledgeAnswerType(action.Type)
			if got != tc.want {
				t.Errorf("stored and searched as %q, so a search for %q would miss it; wanted %q", got, tc.want, tc.want)
			}
			if !got.IsValid() {
				t.Errorf("%q is not a member of the enum, so no other door accepts it", got)
			}
		})
	}
}

// Reflects the schema as registry.go builds the live definition, so it is the one the model is shown.
func TestArgs_GraphitiSearchAction_SchemaCarriesEveryField(t *testing.T) {
	schema := reflector.Reflect(&GraphitiSearchAction{})

	raw, err := json.Marshal(schema)
	if err != nil {
		t.Fatalf("failed to marshal schema: %v", err)
	}

	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("failed to unmarshal schema into a generic map: %v", err)
	}

	properties, ok := doc["properties"].(map[string]any)
	if !ok {
		t.Fatalf("schema has no 'properties' object, got: %s", raw)
	}

	wantFields := []string{
		"search_type", "query", "max_results", "time_start", "time_end",
		"center_node_uuid", "max_depth", "node_labels", "edge_types",
		"diversity_level", "min_mentions", "recency_window", "message",
	}
	for _, field := range wantFields {
		if _, ok := properties[field]; !ok {
			t.Errorf("expected field %q in the JSON schema 'properties' but it is missing (full schema below)\n%s", field, raw)
		}
	}
	if len(properties) != len(wantFields) {
		t.Errorf("expected exactly %d properties, got %d: %v", len(wantFields), len(properties), slices.Collect(maps.Keys(properties)))
	}

	requiredRaw, ok := doc["required"].([]any)
	if !ok {
		t.Fatalf("schema has no 'required' array, got: %s", raw)
	}
	var required []string
	for _, r := range requiredRaw {
		s, ok := r.(string)
		if !ok {
			t.Fatalf("required entry is not a string: %v", r)
		}
		required = append(required, s)
	}
	wantRequired := []string{"search_type", "query", "message"}
	if len(required) != len(wantRequired) {
		t.Fatalf("expected required=%v, got %v", wantRequired, required)
	}
	for _, field := range wantRequired {
		if !slices.Contains(required, field) {
			t.Errorf("expected %q to be in the required list, got %v", field, required)
		}
	}

	centerNodeUUID, ok := properties["center_node_uuid"].(map[string]any)
	if !ok {
		t.Fatalf("center_node_uuid property is not an object: %v", properties["center_node_uuid"])
	}
	centerDesc, _ := centerNodeUUID["description"].(string)
	if !strings.Contains(centerDesc, "NEVER invent") {
		t.Errorf("expected center_node_uuid description to warn against inventing a value, got: %q", centerDesc)
	}
	if !strings.Contains(centerDesc, "UUID:") {
		t.Errorf("expected center_node_uuid description to reference the 'UUID:' field agents must copy from, got: %q", centerDesc)
	}

	nodeLabels, ok := properties["node_labels"].(map[string]any)
	if !ok {
		t.Fatalf("node_labels property is not an object: %v", properties["node_labels"])
	}
	nodeLabelsDesc, _ := nodeLabels["description"].(string)
	if !strings.Contains(nodeLabelsDesc, "PascalCase") {
		t.Errorf("expected node_labels description to mention PascalCase casing, got: %q", nodeLabelsDesc)
	}
}

func TestArgs_LenientLists_RepairAnUnderEscapedList(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		args  string
		check func(t *testing.T, args string)
	}{
		{
			name: "a regex escaped for one nesting level instead of two",
			args: `{"subtasks":"[{\"title\":\"hunt\",\"description\":\"match FLAG\\{[a-f0-9]{64}\\}\"}]","message":"planned"}`,
			check: func(t *testing.T, args string) {
				var got SubtaskList
				if err := json.Unmarshal([]byte(args), &got); err != nil {
					t.Fatalf("the plan was refused: %v", err)
				}
				want := SubtaskInfos{{Title: "hunt", Description: `match FLAG\{[a-f0-9]{64}\}`}}
				if !reflect.DeepEqual(got.Subtasks, want) {
					t.Errorf("decoded %+v, want %+v", got.Subtasks, want)
				}
			},
		},
		{
			name: "hex escapes escaped for one nesting level instead of two",
			args: `{"operations":"[{\"op\":\"add\",\"title\":\"copy\",\"description\":\"bytes \\xff\\xfe\"}]","message":"one step"}`,
			check: func(t *testing.T, args string) {
				var got SubtaskPatch
				if err := json.Unmarshal([]byte(args), &got); err != nil {
					t.Fatalf("the batch was refused: %v", err)
				}
				want := SubtaskOperations{{Op: SubtaskOpAdd, Title: "copy", Description: `bytes \xff\xfe`}}
				if !reflect.DeepEqual(got.Operations, want) {
					t.Errorf("decoded %+v, want %+v", got.Operations, want)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tt.check(t, tt.args)
		})
	}
}

func TestArgs_RepairJSONStringEscapes_LeavesEverythingElseByteIdentical(t *testing.T) {
	t.Parallel()

	// A payload that already parses must survive untouched: the repair only ever
	// runs after a failure, and doubling inside a correct payload would corrupt it.
	unchanged := []string{
		`[{"title":"recon","description":"map the surface"}]`,
		`[{"description":"a quote \" and a newline \n and a tab \t"}]`,
		`[{"description":"a unicode escape \u00e9 stays one escape"}]`,
		`[{"description":"a slash \/ and a backslash \\ are both legal"}]`,
		`{"op":"add"}`,
		``,
	}
	for _, in := range unchanged {
		if got := repairJSONStringEscapes(in); got != in {
			t.Errorf("repair rewrote a legal payload\n in: %s\nout: %s", in, got)
		}
	}

	repaired := map[string]string{
		`["FLAG\{x\}"]`: `["FLAG\\{x\\}"]`,
		`["\xff"]`:      `["\\xff"]`,
		`["C:\users"]`:  `["C:\\users"]`,
		`["\u00zz"]`:    `["\\u00zz"]`,
		`["trailing\`:   `["trailing\\`,
	}
	for in, want := range repaired {
		if got := repairJSONStringEscapes(in); got != want {
			t.Errorf("repair of %s\n got: %s\nwant: %s", in, got, want)
		}
	}

	// A backslash outside a string literal is not the model's slip and is left alone.
	if got := repairJSONStringEscapes(`[\]`); got != `[\]` {
		t.Errorf("repair touched a backslash outside a string: %s", got)
	}
}

func TestArgs_TaskResult_RequiresAnExplicitSuccessFlag(t *testing.T) {
	t.Parallel()

	// An omitted flag must stay distinguishable from false: decoding it as false
	// records finished work as a failed task, and decoding it as true hides a
	// real failure.
	tests := []struct {
		name        string
		args        string
		wantValid   bool
		wantOutcome bool
	}{
		{name: "an explicit success", args: `{"success":true,"result":"r","message":"m"}`, wantValid: true, wantOutcome: true},
		{name: "an explicit failure", args: `{"success":false,"result":"r","message":"m"}`, wantValid: true, wantOutcome: false},
		{name: "a quoted success", args: `{"success":"true","result":"r","message":"m"}`, wantValid: true, wantOutcome: true},
		{name: "the flag omitted", args: `{"result":"SUCCESS - flag recovered","message":"m"}`, wantValid: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var task TaskResult
			if err := json.Unmarshal([]byte(tt.args), &task); err != nil {
				t.Fatalf("decoding failed: %v", err)
			}
			var done Done
			if err := json.Unmarshal([]byte(tt.args), &done); err != nil {
				t.Fatalf("decoding failed: %v", err)
			}

			taskErr, doneErr := task.Validate(), done.Validate()
			if tt.wantValid {
				if taskErr != nil {
					t.Fatalf("TaskResult was refused: %v", taskErr)
				}
				if doneErr != nil {
					t.Fatalf("Done was refused: %v", doneErr)
				}
				if got := task.Success.Bool(); got != tt.wantOutcome {
					t.Errorf("TaskResult success is %v, want %v", got, tt.wantOutcome)
				}
				if got := done.Success.Bool(); got != tt.wantOutcome {
					t.Errorf("Done success is %v, want %v", got, tt.wantOutcome)
				}

				return
			}

			for label, err := range map[string]error{"TaskResult": taskErr, "Done": doneErr} {
				if err == nil {
					t.Fatalf("%s accepted a report with no success flag", label)
				}
				if !strings.Contains(err.Error(), "success") {
					t.Errorf("%s refusal %q does not name the field", label, err)
				}
			}
			if task.Success != nil || done.Success != nil {
				t.Error("an omitted flag must decode to nil, not to a boolean")
			}
		})
	}
}

// A zero-page batch is the honest report of a robots-only crawl: no url, no keywords,
// but the three prose fields are still what the caller reads.
func TestArgs_CollectResult_RefusesASignalSourcedFromAnotherPage(t *testing.T) {
	t.Parallel()

	cr := CollectResult{
		Result:         "The GPT-6.2 article was collected.",
		Message:        "Article read.",
		Summary:        "One article about GPT-6.2; nothing about Sense Nova appears on it.",
		URL:            "https://qbitai.com/2026/11/511779.html",
		Keywords:       []string{"gpt-6.2"},
		HotSignals:     []HotSignal{{Term: "sense nova 6.9 flash", Weight: 0.85, Source: "title", SourceURL: "https://qbitai.com/2026/12/600001.html"}},
		Evidence:       []string{"screenshots/flow-45/511779.png"},
		PagesCollected: 1,
	}

	err := cr.Validate()
	if err == nil {
		t.Fatal("a term read on another page was accepted in this page's payload")
	}
	for _, want := range []string{
		"sense nova 6.9 flash",
		"https://qbitai.com/2026/11/511779.html",
		"https://qbitai.com/2026/12/600001.html",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("refusal %q does not name %q", err, want)
		}
	}

	cr.HotSignals[0].SourceURL = "https://qbitai.com/2026/11/511779.html#comments"
	if err := cr.Validate(); err != nil {
		t.Fatalf("a signal read on the payload's own page was refused: %v", err)
	}
}

func TestArgs_CollectResult_RefusesEvidenceOutsideTheWorkspace(t *testing.T) {
	t.Parallel()

	flowDataDir := filepath.Join(t.TempDir(), "flow-45-data")
	saved := filepath.Join(flowDataDir, "container", "page.html")
	if err := os.MkdirAll(filepath.Dir(saved), 0o755); err != nil {
		t.Fatalf("creating the flow data directory: %v", err)
	}
	if err := os.WriteFile(saved, []byte("<html></html>"), 0o644); err != nil {
		t.Fatalf("writing the saved page: %v", err)
	}

	base := CollectResult{
		Result:         "Page collected.",
		Message:        "Page read.",
		Summary:        "One page.",
		URL:            "https://a.example/news/x",
		Keywords:       []string{"ai chip"},
		HotSignals:     []HotSignal{{Term: "ai chip", Weight: 0.8, Source: "title", SourceURL: "https://a.example/news/x"}},
		PagesCollected: 1,
	}

	for _, tc := range []struct {
		name     string
		evidence string
		wantErr  bool
	}{
		{"a sandbox tmp path is refused", "/tmp/x.html", true},
		{"a path climbing out is refused", "../etc/passwd", true},
		{"a bare flow directory is a workspace-relative path and is accepted", "flow-45/a.png", false},
		{"a screenshots path is accepted", "screenshots/flow-45/a.png", false},
		{"a saved workspace file is accepted", "container/page.html", false},
		{"a sandbox file not synced back yet is accepted", "subtask-180-groundtruth.md", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			cr := base
			cr.Evidence = []string{tc.evidence}
			err := cr.ValidateInWorkspace(flowDataDir)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("evidence %q was accepted", tc.evidence)
				}
				if !strings.Contains(err.Error(), tc.evidence) {
					t.Errorf("refusal %q does not name the path %q", err, tc.evidence)
				}
				return
			}
			if err != nil {
				t.Fatalf("evidence %q was refused: %v", tc.evidence, err)
			}
		})
	}
}

func TestArgs_CollectResult_RequiresTheFourFieldsWhenPagesWereCollected(t *testing.T) {
	t.Parallel()

	complete := CollectResult{
		Result:         "Page collected.",
		Message:        "Page read.",
		Summary:        "One page.",
		URL:            "https://a.example/news/x",
		Keywords:       []string{"ai chip"},
		HotSignals:     []HotSignal{{Term: "ai chip", Weight: 0.8, Source: "title", SourceURL: "https://a.example/news/x"}},
		Evidence:       []string{"screenshots/flow-1/x.png"},
		PagesCollected: 1,
	}
	if err := complete.Validate(); err != nil {
		t.Fatalf("a complete one-page payload was refused: %v", err)
	}

	for _, tc := range []struct {
		name   string
		field  string
		want   string
		change func(*CollectResult)
	}{
		{"a missing url", "url", "url is required", func(cr *CollectResult) { cr.URL = "" }},
		{"an empty keyword list", "keywords", "keywords is required", func(cr *CollectResult) { cr.Keywords = nil }},
		{"an empty signal list", "hot_signals", "hot_signals is required", func(cr *CollectResult) { cr.HotSignals = nil }},
		{"an empty evidence list", "evidence", "evidence is required", func(cr *CollectResult) { cr.Evidence = nil }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			cr := complete
			tc.change(&cr)
			err := cr.Validate()
			if err == nil {
				t.Fatalf("a one-page payload with no %s was accepted", tc.field)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("refusal %q does not say %q", err, tc.want)
			}
		})
	}
}

func TestArgs_CollectResult_AcceptsAnEmptyBatchWithoutEvidence(t *testing.T) {
	t.Parallel()

	cr := CollectResult{
		Result:         "robots.txt disallows every path on the seed",
		Message:        "Nothing was fetchable from this host.",
		Summary:        "The seed publishes only a robots refusal; nothing about its content is known.",
		PagesCollected: 0,
	}

	if err := cr.ValidateInWorkspace(filepath.Join(t.TempDir(), "flow-1-data")); err != nil {
		t.Fatalf("an honest zero-page batch was refused: %v", err)
	}
}

// A zero-page batch is the honest report of a robots-only crawl: no url, no keywords,
// but the three prose fields are still what the caller reads.
func TestArgs_CollectResult_ZeroPagesAcceptsARobotsOnlyBatch(t *testing.T) {
	t.Parallel()

	honest := CollectResult{
		Result:         "robots.txt disallows every path on the seed",
		Message:        "Nothing was fetchable from this host.",
		Summary:        "The seed publishes only a robots refusal; nothing about its content is known.",
		PagesCollected: 0,
	}

	if err := honest.Validate(); err != nil {
		t.Fatalf("a robots-only batch with zero pages was refused: %v", err)
	}

	tests := []struct {
		name   string
		want   string
		change func(*CollectResult)
	}{
		{"result is still required", "result", func(cr *CollectResult) { cr.Result = "  " }},
		{"message is still required", "message", func(cr *CollectResult) { cr.Message = "\t" }},
		{"summary is still required", "summary", func(cr *CollectResult) { cr.Summary = "" }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cr := honest
			tt.change(&cr)
			err := cr.Validate()
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("Validate() = %v, want a refusal naming %q", err, tt.want)
			}
		})
	}
}

func TestArgs_CollectResult_AcceptsLegitimateRecords(t *testing.T) {
	t.Parallel()

	cr := CollectResult{
		Result:         "The product listing was collected.",
		Message:        "Two products read.",
		Summary:        "Two products on the listing page; the second page was not checked.",
		URL:            "https://a.example/products",
		Keywords:       []string{"widget"},
		HotSignals:     []HotSignal{{Term: "widget", Weight: 0.6, Source: "heading", SourceURL: "https://a.example/products"}},
		Evidence:       []string{"screenshots/flow-1/products.png"},
		PagesCollected: 1,
		Records: []map[string]any{
			{"record_type": "product", "name": "Widget", "price": "9.99", "source_url": "https://a.example/products"},
			{"record_type": "product", "name": "Gadget", "price": "19.99", "source_url": "https://a.example/products?page=2"},
		},
	}

	if err := cr.Validate(); err != nil {
		t.Fatalf("two records with source_url were refused: %v", err)
	}
}

func TestArgs_CollectResult_RequiresARecordType(t *testing.T) {
	t.Parallel()

	base := CollectResult{
		Result:         "The product listing was collected.",
		Message:        "Products read.",
		Summary:        "One listing page was read.",
		URL:            "https://a.example/products",
		PagesCollected: 1,
	}

	for _, tc := range []struct {
		name   string
		record map[string]any
		want   []string
	}{
		{
			"a missing record_type is refused",
			map[string]any{"name": "Widget", "source_url": "https://a.example/products"},
			[]string{"records[0]", "record_type", "missing"},
		},
		{
			"an empty record_type is refused",
			map[string]any{"record_type": "  ", "name": "Widget", "source_url": "https://a.example/products"},
			[]string{"records[0]", "record_type", "empty"},
		},
		{
			"a non-snake_case record_type is refused",
			map[string]any{"record_type": "GPU Model", "name": "Widget", "source_url": "https://a.example/products"},
			[]string{"records[0]", "record_type", "snake_case"},
		},
		{
			"a non-string record_type is refused",
			map[string]any{"record_type": 42, "name": "Widget", "source_url": "https://a.example/products"},
			[]string{"records[0]", "record_type"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			cr := base
			cr.Records = []map[string]any{tc.record}
			err := cr.Validate()
			if err == nil {
				t.Fatalf("record %v was accepted", tc.record)
			}
			for _, want := range tc.want {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("refusal %q does not name %q", err, want)
				}
			}
		})
	}

	valid := base
	valid.Records = []map[string]any{{"record_type": "gpu_model", "name": "RTX 4090", "source_url": "https://a.example/products"}}
	if err := valid.Validate(); err != nil {
		t.Fatalf("a snake_case record_type was refused: %v", err)
	}
}

func TestArgs_CollectResult_ValidatesContentHashAndRecordFingerprint(t *testing.T) {
	t.Parallel()

	const validHash = "sha256:6573a05c142a5f27db3de8208a90b3e51436cde7626fd18dbac2595574cff4a1"
	base := CollectResult{
		Result:         "The product listing was collected.",
		Message:        "Products read.",
		Summary:        "One listing page was read.",
		URL:            "https://a.example/products",
		PagesCollected: 1,
	}

	for _, tc := range []struct {
		name    string
		record  map[string]any
		wantErr bool
		want    []string
	}{
		{
			name:    "a placeholder is refused",
			record:  map[string]any{"record_type": "product", "name": "Widget", "source_url": "https://a.example/products", "content_hash": "sha256:PLACEHOLDER"},
			wantErr: true,
			want:    []string{"records[0]", "content_hash", "sha256", "record_fingerprint"},
		},
		{
			name:    "an uppercase hash is refused",
			record:  map[string]any{"record_type": "product", "name": "Widget", "source_url": "https://a.example/products", "content_hash": "sha256:" + strings.Repeat("A", 64)},
			wantErr: true,
			want:    []string{"records[0]", "content_hash", "sha256", "record_fingerprint"},
		},
		{
			name:    "a short hash is refused",
			record:  map[string]any{"record_type": "product", "name": "Widget", "source_url": "https://a.example/products", "content_hash": "sha256:" + strings.Repeat("a", 63)},
			wantErr: true,
			want:    []string{"records[0]", "content_hash", "sha256", "record_fingerprint"},
		},
		{
			name:    "a non-string hash is refused",
			record:  map[string]any{"record_type": "product", "name": "Widget", "source_url": "https://a.example/products", "content_hash": 42},
			wantErr: true,
			want:    []string{"records[0]", "content_hash", "sha256", "record_fingerprint"},
		},
		{
			name:   "a 64-hex sha256 is accepted",
			record: map[string]any{"record_type": "product", "name": "Widget", "source_url": "https://a.example/products", "content_hash": validHash},
		},
		{
			name:   "a record_fingerprint without a content_hash is accepted",
			record: map[string]any{"record_type": "repository", "name": "repo", "source_url": "https://a.example/products", "record_fingerprint": "sha256(html_url|full_name|updated_at)=" + validHash},
		},
		{
			name:   "a record_fingerprint beside a valid content_hash is accepted",
			record: map[string]any{"record_type": "repository", "name": "repo", "source_url": "https://a.example/products", "content_hash": validHash, "record_fingerprint": "sha256(html_url|full_name|updated_at)=" + validHash},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			cr := base
			cr.Records = []map[string]any{tc.record}
			err := cr.Validate()
			if !tc.wantErr {
				if err != nil {
					t.Fatalf("record %v was refused: %v", tc.record, err)
				}
				return
			}
			if err == nil {
				t.Fatalf("record %v was accepted", tc.record)
			}
			for _, want := range tc.want {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("refusal %q does not name %q", err, want)
				}
			}
		})
	}

	withRecord := base
	withRecord.Records = []map[string]any{{"record_type": "product", "name": "Widget", "source_url": "https://a.example/products"}}
	withRecord.ContentHash = "sha256:PLACEHOLDER"
	err := withRecord.Validate()
	if err == nil || !strings.Contains(err.Error(), "content_hash") || !strings.Contains(err.Error(), "record_fingerprint") {
		t.Fatalf("Validate() = %v, want the payload content_hash refusal to name content_hash and record_fingerprint", err)
	}
	withRecord.ContentHash = validHash
	if err := withRecord.Validate(); err != nil {
		t.Fatalf("a valid payload content_hash was refused: %v", err)
	}
}

func TestArgs_CollectResult_RefusesARecordWithoutASourceURL(t *testing.T) {
	t.Parallel()

	base := CollectResult{
		Result:         "The product listing was collected.",
		Message:        "Two products read.",
		Summary:        "Two products on the listing page.",
		URL:            "https://a.example/products",
		Keywords:       []string{"widget"},
		HotSignals:     []HotSignal{{Term: "widget", Weight: 0.6, Source: "heading", SourceURL: "https://a.example/products"}},
		Evidence:       []string{"screenshots/flow-1/products.png"},
		PagesCollected: 1,
		Records: []map[string]any{
			{"name": "Widget", "source_url": "https://a.example/products"},
			{"name": "Gadget", "source_url": "https://a.example/products"},
		},
	}

	for _, tc := range []struct {
		name    string
		records []map[string]any
		index   string
	}{
		{
			"a missing source_url",
			[]map[string]any{
				{"name": "Widget", "source_url": "https://a.example/products"},
				{"name": "Gadget"},
			},
			"records[1]",
		},
		{
			"a blank source_url",
			[]map[string]any{{"name": "Widget", "source_url": "   "}},
			"records[0]",
		},
		{
			"a non-string source_url",
			[]map[string]any{{"name": "Widget", "source_url": 42}},
			"records[0]",
		},
		{
			"a null record",
			[]map[string]any{nil},
			"records[0]",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			cr := base
			cr.Records = tc.records
			err := cr.Validate()
			if err == nil {
				t.Fatal("a record without a non-empty string source_url was accepted")
			}
			for _, want := range []string{tc.index, "source_url"} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("refusal %q does not name %q", err, want)
				}
			}
		})
	}
}

func TestArgs_CollectResult_RefusesTooManyRecords(t *testing.T) {
	t.Parallel()

	records := make([]map[string]any, maxCollectRecords+1)
	for i := range records {
		records[i] = map[string]any{"record_type": "product", "name": fmt.Sprintf("item %d", i), "source_url": "https://a.example/products"}
	}
	cr := CollectResult{
		Result:         "The product listing was collected.",
		Message:        "Products read.",
		Summary:        "A long listing.",
		URL:            "https://a.example/products",
		Keywords:       []string{"widget"},
		HotSignals:     []HotSignal{{Term: "widget", Weight: 0.6, Source: "heading", SourceURL: "https://a.example/products"}},
		Evidence:       []string{"screenshots/flow-1/products.png"},
		PagesCollected: 1,
		Records:        records,
	}

	err := cr.Validate()
	if err == nil {
		t.Fatal("201 records were accepted in one payload")
	}
	for _, want := range []string{"201", "200", "split", "payloads"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("refusal %q does not name %q", err, want)
		}
	}
}

func TestArgs_CollectResult_RefusesOversizedRecords(t *testing.T) {
	t.Parallel()

	records := []map[string]any{{
		"record_type": "product",
		"name":        "Widget",
		"body":        strings.Repeat("x", 256*1024),
		"source_url":  "https://a.example/products",
	}}
	cr := CollectResult{
		Result:         "The product listing was collected.",
		Message:        "One product read.",
		Summary:        "One overlong record.",
		URL:            "https://a.example/products",
		Keywords:       []string{"widget"},
		HotSignals:     []HotSignal{{Term: "widget", Weight: 0.6, Source: "heading", SourceURL: "https://a.example/products"}},
		Evidence:       []string{"screenshots/flow-1/products.png"},
		PagesCollected: 1,
		Records:        records,
	}

	err := cr.Validate()
	if err == nil {
		t.Fatal("records over 256 KiB were accepted in one payload")
	}
	for _, want := range []string{"256 KiB", "split", "payloads"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("refusal %q does not name %q", err, want)
		}
	}
}

func TestArgs_CollectResult_RefusesSavedDataEvidenceWithoutRecords(t *testing.T) {
	t.Parallel()

	complete := CollectResult{
		Result:         "The product listing was collected.",
		Message:        "Products read.",
		Summary:        "One listing page was read.",
		URL:            "https://a.example/products",
		Keywords:       []string{"widget"},
		HotSignals:     []HotSignal{{Term: "widget", Weight: 0.6, Source: "heading", SourceURL: "https://a.example/products"}},
		PagesCollected: 1,
	}

	for _, tc := range []struct {
		name     string
		evidence string
		wantErr  bool
	}{
		{"a json backup is refused", "saved/part2_records.json", true},
		{"a jsonl backup is refused", "saved/part2_records.jsonl", true},
		{"a csv export is refused", "saved/rows.csv", true},
		{"a markdown note is accepted", "notes/collection.md", false},
		{"a screenshot is accepted", "screenshots/flow-1/products.png", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			cr := complete
			cr.Evidence = []string{tc.evidence}
			err := cr.Validate()
			if !tc.wantErr {
				if err != nil {
					t.Fatalf("evidence %q was refused: %v", tc.evidence, err)
				}
				return
			}
			if err == nil {
				t.Fatalf("an empty records with evidence %q was accepted", tc.evidence)
			}
			for _, want := range []string{tc.evidence, "records", "backup"} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("refusal %q does not name %q", err, want)
				}
			}
		})
	}

	backedUp := complete
	backedUp.Evidence = []string{"saved/part2_records.json"}
	backedUp.Records = []map[string]any{{"record_type": "product", "name": "Widget", "source_url": "https://a.example/products"}}
	if err := backedUp.Validate(); err != nil {
		t.Fatalf("a data file cited alongside records was refused: %v", err)
	}
}

func TestArgs_CollectResult_RefusesBadRecordURLs(t *testing.T) {
	t.Parallel()

	base := CollectResult{
		Result:         "The product listing was collected.",
		Message:        "Products read.",
		Summary:        "One listing page was read.",
		URL:            "https://a.example/products",
		PagesCollected: 1,
	}

	for _, tc := range []struct {
		name    string
		record  map[string]any
		key     string
		wantErr bool
	}{
		{"a relative source_url is refused", map[string]any{"record_type": "product", "name": "Widget", "source_url": "a.example/products"}, "source_url", true},
		{"a non-http source_url is refused", map[string]any{"record_type": "product", "name": "Widget", "source_url": "ftp://a.example/products"}, "source_url", true},
		{"a page_url that is not a URL is refused", map[string]any{"record_type": "product", "name": "Widget", "source_url": "https://a.example/products", "page_url": "not a url"}, "page_url", true},
		{"an absolute page_url is accepted", map[string]any{"record_type": "product", "name": "Widget", "source_url": "https://a.example/products", "page_url": "https://a.example/products?page=2"}, "", false},
		{"a sentinel URL value is accepted", map[string]any{"record_type": "product", "name": "Widget", "source_url": "https://a.example/products", "thumbnail_url": "N/A"}, "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			cr := base
			cr.Records = []map[string]any{tc.record}
			err := cr.Validate()
			if !tc.wantErr {
				if err != nil {
					t.Fatalf("record %v was refused: %v", tc.record, err)
				}
				return
			}
			if err == nil {
				t.Fatalf("record %v was accepted", tc.record)
			}
			for _, want := range []string{"records[0]", tc.key} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("refusal %q does not name %q", err, want)
				}
			}
		})
	}
}

func TestArgs_CollectResult_ValidatesImageURLs(t *testing.T) {
	t.Parallel()

	base := CollectResult{
		Result:         "The product listing was collected.",
		Message:        "Products read.",
		Summary:        "One listing page was read.",
		URL:            "https://a.example/products",
		PagesCollected: 1,
	}

	for _, tc := range []struct {
		name     string
		imageURL string
		wantErr  bool
	}{
		{"a json image_url is refused", "https://pyrodrone.com/cdn/shop/products/see-records.json", true},
		{"an extensionless image_url is accepted", "https://cdn.example/products/1234", false},
		{"a webp image_url is accepted", "https://cdn.example/products/head.webp", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			cr := base
			cr.Records = []map[string]any{{"record_type": "product", "name": "Widget", "image_url": tc.imageURL, "source_url": "https://a.example/products"}}
			err := cr.Validate()
			if !tc.wantErr {
				if err != nil {
					t.Fatalf("image_url %q was refused: %v", tc.imageURL, err)
				}
				return
			}
			if err == nil {
				t.Fatalf("image_url %q was accepted", tc.imageURL)
			}
			for _, want := range []string{"records[0]", "image_url", "image extension", tc.imageURL} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("refusal %q does not name %q", err, want)
				}
			}
		})
	}
}

func TestArgs_CollectResult_RefusesOverlongRecordFields(t *testing.T) {
	t.Parallel()

	base := CollectResult{
		Result:         "The product listing was collected.",
		Message:        "Products read.",
		Summary:        "One listing page was read.",
		URL:            "https://a.example/products",
		PagesCollected: 1,
	}

	for _, tc := range []struct {
		name    string
		length  int
		wantErr bool
	}{
		{"a 4000-character field is accepted", 4000, false},
		{"a 4001-character field is refused", 4001, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			cr := base
			cr.Records = []map[string]any{{
				"record_type": "product",
				"name":        "Widget",
				"description": strings.Repeat("x", tc.length),
				"source_url":  "https://a.example/products",
			}}
			err := cr.Validate()
			if !tc.wantErr {
				if err != nil {
					t.Fatalf("a %d-character field was refused: %v", tc.length, err)
				}
				return
			}
			if err == nil {
				t.Fatalf("a %d-character field was accepted", tc.length)
			}
			for _, want := range []string{"records[0]", "description", "4000"} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("refusal %q does not name %q", err, want)
				}
			}
		})
	}
}

func TestArgs_CollectResult_RefusesDuplicateAndSourceOnlyRecords(t *testing.T) {
	t.Parallel()

	base := CollectResult{
		Result:         "The product listing was collected.",
		Message:        "Products read.",
		Summary:        "One listing page was read.",
		URL:            "https://a.example/products",
		PagesCollected: 1,
	}

	for _, tc := range []struct {
		name    string
		records []map[string]any
		want    []string
	}{
		{
			"an exact duplicate row",
			[]map[string]any{
				{"record_type": "product", "name": "Widget", "price": "9.99", "source_url": "https://a.example/products"},
				{"price": "9.99", "source_url": "https://a.example/products", "name": "Widget", "record_type": "product"},
			},
			[]string{"records[1]", "duplicate"},
		},
		{
			"a source_url-only row",
			[]map[string]any{{"record_type": "product", "source_url": "https://a.example/products"}},
			[]string{"records[0]", "source_url"},
		},
		{
			"a source_url row with a blank extra field",
			[]map[string]any{{"record_type": "product", "name": "   ", "source_url": "https://a.example/products"}},
			[]string{"records[0]", "source_url"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			cr := base
			cr.Records = tc.records
			err := cr.Validate()
			if err == nil {
				t.Fatalf("records %v were accepted", tc.records)
			}
			for _, want := range tc.want {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("refusal %q does not name %q", err, want)
				}
			}
		})
	}
}

func TestArgs_DatasetResult_ValidatesTheCuratedDataset(t *testing.T) {
	t.Parallel()

	valid := DatasetResult{
		Message: "One product was curated.",
		Summary: "One row, read on one page.",
		Fields: []DatasetField{
			{Name: "name", Type: "string", Description: "Product name."},
			{Name: "source_url", Type: "string", Description: "Page the row was read on."},
		},
		Items: []map[string]any{
			{"record_type": "product", "name": "Widget", "source_url": "https://a.example/products", "license": "未知"},
		},
		Groups: []DatasetGroup{{Field: "source_url", Value: "https://a.example/products", Count: 1}},
		Stats: map[string]any{
			"total":      1,
			"per_type":   map[string]any{"product": 1},
			"per_source": map[string]any{"https://a.example/products": 1},
		},
		Notes: []string{"No duplicates."},
	}

	for _, tc := range []struct {
		name    string
		mutate  func(*DatasetResult)
		wantErr bool
		want    []string
	}{
		{
			name:   "a valid dataset is accepted",
			mutate: func(*DatasetResult) {},
		},
		{
			name:    "empty items are refused",
			mutate:  func(d *DatasetResult) { d.Items = nil },
			wantErr: true,
			want:    []string{"items must not be empty", "accepted records"},
		},
		{
			name:    "a missing message is refused",
			mutate:  func(d *DatasetResult) { d.Message = "   " },
			wantErr: true,
			want:    []string{"message"},
		},
		{
			name:    "a missing stats total is refused",
			mutate:  func(d *DatasetResult) { d.Stats = nil },
			wantErr: true,
			want:    []string{"stats.total", "required", "1"},
		},
		{
			name:    "a stats total that differs from the item count is refused",
			mutate:  func(d *DatasetResult) { d.Stats = map[string]any{"total": 2} },
			wantErr: true,
			want:    []string{"stats.total", "2", "1"},
		},
		{
			name: "a per_type sum that differs from the total is refused",
			mutate: func(d *DatasetResult) {
				d.Stats = map[string]any{"total": 1, "per_type": map[string]any{"product": 2}}
			},
			wantErr: true,
			want:    []string{"stats.per_type", "sum", "2", "1"},
		},
		{
			name: "a per_source sum that differs from the total is refused",
			mutate: func(d *DatasetResult) {
				d.Stats = map[string]any{"total": 1, "per_source": map[string]any{"https://a.example/products": 2}}
			},
			wantErr: true,
			want:    []string{"stats.per_source", "sum", "2", "1"},
		},
		{
			name: "a non-integer per_source count is refused",
			mutate: func(d *DatasetResult) {
				d.Stats = map[string]any{"total": 1, "per_source": map[string]any{"https://a.example/products": "one"}}
			},
			wantErr: true,
			want:    []string{"stats.per_source", "integer"},
		},
		{
			name: "a metadata-only item is refused",
			mutate: func(d *DatasetResult) {
				d.Items = []map[string]any{{"record_type": "metadata", "source_url": "https://a.example/products"}}
			},
			wantErr: true,
			want:    []string{"items[0]", "metadata", "data field"},
		},
		{
			name:    "a non-object item is refused",
			mutate:  func(d *DatasetResult) { d.Items = []map[string]any{nil} },
			wantErr: true,
			want:    []string{"items[0]", "object"},
		},
		{
			name: "more than 200 items are refused",
			mutate: func(d *DatasetResult) {
				items := make([]map[string]any, maxDatasetItems+1)
				for i := range items {
					items[i] = map[string]any{
						"name":       fmt.Sprintf("item %d", i),
						"source_url": "https://a.example/products",
					}
				}
				d.Items = items
			},
			wantErr: true,
			want:    []string{"201", "200", "split across tasks", "summarise"},
		},
		{
			name: "an item with a non-http URL is refused",
			mutate: func(d *DatasetResult) {
				d.Items = []map[string]any{{"name": "Widget", "source_url": "ftp://a.example/products"}}
			},
			wantErr: true,
			want:    []string{"items[0]", "source_url", "absolute http or https URL"},
		},
		{
			name: "a placeholder URL is accepted",
			mutate: func(d *DatasetResult) {
				d.Items = []map[string]any{{"name": "Widget", "source_url": "https://a.example/products", "image_url": "N/A"}}
			},
		},
		{
			name: "an oversized dataset is refused",
			mutate: func(d *DatasetResult) {
				d.Items = []map[string]any{{
					"name":       "Widget",
					"body":       strings.Repeat("x", maxDatasetBytes),
					"source_url": "https://a.example/products",
				}}
			},
			wantErr: true,
			want:    []string{"256 KiB", "split across tasks", "summarise"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			dataset := valid
			tc.mutate(&dataset)
			err := dataset.Validate()
			if !tc.wantErr {
				if err != nil {
					t.Fatalf("a valid dataset was refused: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatal("an invalid dataset was accepted")
			}
			for _, want := range tc.want {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("refusal %q does not name %q", err, want)
				}
			}
		})
	}
}

func TestArgs_DatasetResult_RefusesANonObjectJSONItem(t *testing.T) {
	t.Parallel()

	var dataset DatasetResult
	err := json.Unmarshal([]byte(`{"message":"curated","items":["not an object"]}`), &dataset)
	if err == nil {
		t.Fatal("a JSON array of strings was accepted as items")
	}
}

func TestArgs_CollectResult_RecordsWaiveTheKeywordFields(t *testing.T) {
	t.Parallel()

	withRecords := CollectResult{
		Result:         "The product listing was collected.",
		Message:        "Products read.",
		Summary:        "One listing page was read.",
		URL:            "https://a.example/products",
		PagesCollected: 1,
		Records:        []map[string]any{{"record_type": "product", "name": "Widget", "source_url": "https://a.example/products"}},
	}
	if err := withRecords.Validate(); err != nil {
		t.Fatalf("a records payload without keywords, hot_signals or evidence was refused: %v", err)
	}

	withoutURL := withRecords
	withoutURL.URL = ""
	if err := withoutURL.Validate(); err == nil || !strings.Contains(err.Error(), "url is required") {
		t.Errorf("Validate() = %v, want a refusal naming the missing url", err)
	}

	withoutRecords := withRecords
	withoutRecords.Records = nil
	if err := withoutRecords.Validate(); err == nil || !strings.Contains(err.Error(), "keywords is required") {
		t.Errorf("Validate() = %v, want the old keywords refusal when no records are sent", err)
	}
}

// One response must name every defect in a collect_result so the crawler does
// not burn a turn per error; the order is the field order of the payload.
func TestArgs_CollectResult_ReportsEveryDefectAtOnce(t *testing.T) {
	t.Parallel()

	cr := CollectResult{
		PagesCollected: 1,
		Records: []map[string]any{
			{
				"record_type": "product",
				"name":        "Widget",
				"source_url":  "https://a.example/products",
				"description": strings.Repeat("x", maxCollectRecordFieldChars+1),
				"page_url":    "javascript:void(0);",
			},
			{"record_type": "product", "name": "Gadget"},
		},
	}

	err := cr.Validate()
	if err == nil {
		t.Fatal("a payload with several defects was accepted")
	}

	wants := []string{
		"result is required",
		"message is required",
		"summary is required",
		"url is required",
		"records[0]",
		"4000",
		"absolute http or https URL",
		"records[1]",
		"missing source_url",
	}
	last := -1
	for _, want := range wants {
		index := strings.Index(err.Error(), want)
		if index < 0 {
			t.Errorf("refusal does not name %q:\n%s", want, err)
			continue
		}
		if index < last {
			t.Errorf("refusal reports %q out of order:\n%s", want, err)
		}
		last = index
	}
}

func TestArgs_CollectResult_AcceptsSourceURLAliases(t *testing.T) {
	t.Parallel()

	for _, alias := range []string{"url", "page_url", "from_url"} {
		t.Run(alias, func(t *testing.T) {
			t.Parallel()

			record := map[string]any{"record_type": "product", "name": "Widget", alias: "https://a.example/products"}
			cr := CollectResult{
				Result:         "The product listing was collected.",
				Message:        "Products read.",
				Summary:        "One listing page was read.",
				URL:            "https://a.example/products",
				PagesCollected: 1,
				Records:        []map[string]any{record},
			}
			if err := cr.Validate(); err != nil {
				t.Fatalf("a record using the %s alias was refused: %v", alias, err)
			}
			if got := record["source_url"]; got != "https://a.example/products" {
				t.Errorf("record source_url = %v, want the canonical field recorded from %s", got, alias)
			}
			if _, ok := record[alias]; ok {
				t.Errorf("alias %s survived canonicalisation", alias)
			}
		})
	}

	canonicalWins := map[string]any{
		"record_type": "product",
		"name":        "Widget",
		"source_url":  "https://a.example/canonical",
		"url":         "https://a.example/alias",
	}
	cr := CollectResult{
		Result:         "The product listing was collected.",
		Message:        "Products read.",
		Summary:        "One listing page was read.",
		URL:            "https://a.example/canonical",
		PagesCollected: 1,
		Records:        []map[string]any{canonicalWins},
	}
	if err := cr.Validate(); err != nil {
		t.Fatalf("a record carrying both source_url and url was refused: %v", err)
	}
	if got := canonicalWins["source_url"]; got != "https://a.example/canonical" {
		t.Errorf("source_url = %v, want the canonical value to win over the alias", got)
	}
}

func TestArgs_CrawlAction_RejectsInvalidRE2BeforeTheCrawl(t *testing.T) {
	t.Parallel()

	valid := CrawlAction{AllowPaths: []string{`^/news/`, `^/docs/`}, DenyPaths: []string{`^/logout`}}
	if err := valid.Validate(); err != nil {
		t.Fatalf("valid RE2 patterns were refused: %v", err)
	}

	invalid := CrawlAction{
		AllowPaths: []string{`^/(?!en-us)`},
		DenyPaths:  []string{`(`},
	}
	err := invalid.Validate()
	if err == nil {
		t.Fatal("lookahead and an unbalanced group were accepted")
	}
	for _, want := range []string{"allow_paths[0]", "deny_paths[0]", "RE2", "lookahead"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("refusal %q does not name %q", err, want)
		}
	}

	var decoded CrawlAction
	unmarshalErr := json.Unmarshal([]byte(`{"seed_urls":["https://a.example"],"allow_paths":["^/(?!en-us)"]}`), &decoded)
	if unmarshalErr == nil || !strings.Contains(unmarshalErr.Error(), "allow_paths[0]") {
		t.Errorf("UnmarshalJSON accepted a lookahead pattern: %v", unmarshalErr)
	}
}

func TestArgs_SubtaskList_RejectsAMissingSubtasksArray(t *testing.T) {
	t.Parallel()

	var missing SubtaskList
	if err := json.Unmarshal([]byte(`{"message":"one step"}`), &missing); err != nil {
		t.Fatalf("decoding a payload without subtasks failed before validation: %v", err)
	}
	err := missing.Validate()
	if err == nil {
		t.Fatal("a payload without the subtasks array was accepted")
	}
	for _, want := range []string{"subtasks array is missing", "subtask_list", "title", "description"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("refusal %q does not name %q", err, want)
		}
	}

	empty := SubtaskList{Subtasks: SubtaskInfos{}}
	if err := empty.Validate(); err != nil {
		t.Errorf("an explicit empty plan was refused: %v", err)
	}

	valid := SubtaskList{Subtasks: SubtaskInfos{{Title: "read", Description: "read the page"}}}
	if err := valid.Validate(); err != nil {
		t.Errorf("a valid subtask list was refused: %v", err)
	}

	noDescription := SubtaskList{Subtasks: SubtaskInfos{{Title: "read"}}}
	if err := noDescription.Validate(); err == nil || !strings.Contains(err.Error(), "subtasks[0]") || !strings.Contains(err.Error(), "description") {
		t.Errorf("Validate() = %v, want a refusal naming subtasks[0] description", err)
	}
}
