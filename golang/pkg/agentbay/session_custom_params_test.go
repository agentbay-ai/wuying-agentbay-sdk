package agentbay

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	openapiutil "github.com/alibabacloud-go/darabonba-openapi/v2/utils"
	"github.com/alibabacloud-go/tea/tea"
	mcp "github.com/aliyun/wuying-agentbay-sdk/golang/api/client"
)

func customParamsTestClient(t *testing.T, handler http.HandlerFunc) *AgentBay {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	client, err := mcp.NewClient(&openapiutil.Config{Endpoint: tea.String(strings.TrimPrefix(server.URL, "http://"))})
	if err != nil {
		t.Fatal(err)
	}
	client.Protocol = tea.String("http")
	return &AgentBay{APIKey: "test-key", Client: client}
}

func TestSessionCustomParamsGetHTTP(t *testing.T) {
	for _, tc := range []struct {
		name         string
		viaSession   bool
		sessionToken string
	}{
		{name: "client"},
		{name: "session with different stored token", viaSession: true, sessionToken: "invalid-creation-token"},
		{name: "session without stored token", viaSession: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			client := customParamsTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				calls++
				if r.URL.Query().Get("Authorization") != "Bearer test-key" || !reflect.DeepEqual(r.URL.Query()["SessionToken"], []string{" token + "}) {
					t.Errorf("unexpected request: headers=%v query=%v", r.Header, r.URL.Query())
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"RequestId":"get-request","Success":true,"Data":{"CustomParams":{"tenant":"中文 & +"},"SessionId":"session","InstanceId":"instance","RegionId":"region"}}`))
			})
			var result *SessionCustomParamsResult
			var err error
			if tc.viaSession {
				result, err = (&Session{AgentBay: client, Token: tc.sessionToken}).GetCustomParams(" token + ")
			} else {
				result, err = client.GetSessionCustomParams(" token + ")
			}
			if err != nil || result == nil {
				t.Fatalf("result=%+v error=%v", result, err)
			}
			if !result.Success || result.RequestID != "get-request" || result.CustomParams["tenant"] != "中文 & +" || result.SessionID != "session" || result.InstanceID != "instance" || result.RegionID != "region" || calls != 1 {
				t.Fatalf("unexpected result=%+v calls=%d", result, calls)
			}
		})
	}
}

func TestSessionCustomParamsGetResponses(t *testing.T) {
	for _, tc := range []struct {
		name, body, message string
		status              int
		success             bool
	}{
		{"missing data", `{"RequestId":"request","Success":true}`, "", 200, true},
		{"missing map", `{"RequestId":"request","Success":true,"Data":{}}`, "", 200, true},
		{"business failure", `{"RequestId":"request","Success":false,"Code":"Denied","Message":"blocked"}`, "[Denied] blocked", 200, false},
		{"missing success", `{"RequestId":"request","Code":"Denied"}`, "[Denied] Unknown error", 200, false},
		{"unknown failure", `{"RequestId":"request","Success":false}`, "Unknown error", 200, false},
		{"http failure", `{"RequestId":"request","Code":"Forbidden","Message":"blocked"}`, "Failed to get session custom params:", 403, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := customParamsTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			})
			result, err := client.GetSessionCustomParams("token")
			if err != nil || result == nil {
				t.Fatalf("result=%+v error=%v", result, err)
			}
			if result.Success != tc.success || result.RequestID != "request" || !strings.HasPrefix(result.ErrorMessage, tc.message) {
				t.Fatalf("unexpected result: %+v", result)
			}
			if tc.success && (result.CustomParams == nil || len(result.CustomParams) != 0) {
				t.Fatalf("expected initialized empty custom params: %+v", result)
			}
		})
	}
}

func TestSessionCustomParamsValidation(t *testing.T) {
	calls := 0
	client := customParamsTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		t.Error("validation must not send requests")
	})
	for _, token := range []string{"", " \t\n"} {
		result, err := client.GetSessionCustomParams(token)
		if err != nil || result == nil || result.Success || result.ErrorMessage != "session_token is required" {
			t.Fatalf("token=%q result=%+v error=%v", token, result, err)
		}
		result, err = (&Session{AgentBay: client, Token: "invalid-creation-token"}).GetCustomParams(token)
		if err != nil || result == nil || result.Success || result.ErrorMessage != "session_token is required" {
			t.Fatalf("session token=%q result=%+v error=%v", token, result, err)
		}
	}
	if calls != 0 {
		t.Fatalf("validation requests=%d", calls)
	}
	for _, tc := range []struct {
		id      string
		params  map[string]string
		message string
	}{
		{" \n", map[string]string{"key": "value"}, "session_id is required"},
		{"session", nil, "custom_params is required"},
		{"session", map[string]string{}, "custom_params is required"},
		{"session", map[string]string{"key": " \t"}, "custom_params value is required for key: key"},
	} {
		result, err := client.ModifySessionCustomParams(tc.id, tc.params)
		if err != nil || result == nil || result.Success || result.ErrorMessage != tc.message {
			t.Fatalf("case=%+v result=%+v error=%v", tc, result, err)
		}
	}
}

func TestSessionCustomParamsModifyHTTP(t *testing.T) {
	params := map[string]string{"": " value ", "tenant": "中文 & +"}
	for _, tc := range []struct {
		name, body, message string
		status              int
		success             bool
	}{
		{"success", `{"RequestId":"modify-request","Success":true,"Code":"OK","Message":"done","HttpStatusCode":202}`, "", 200, true},
		{"business failure", `{"RequestId":"modify-request","Success":false,"Code":"Denied","Message":"blocked","HttpStatusCode":409}`, "[Denied] blocked", 200, false},
		{"missing success", `{"RequestId":"modify-request"}`, "Unknown error", 200, false},
		{"http failure", `{"RequestId":"modify-request","Code":"Forbidden","Message":"blocked"}`, "Failed to modify session custom params:", 403, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := customParamsTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Error(err)
				}
				if r.PostForm.Get("Authorization") != "Bearer test-key" || r.PostForm.Get("SessionId") != " session " {
					t.Errorf("unexpected request: headers=%v form=%v", r.Header, r.PostForm)
				}
				var got map[string]string
				if err := json.Unmarshal([]byte(r.PostForm.Get("CustomParams")), &got); err != nil || !reflect.DeepEqual(got, params) {
					t.Errorf("custom params=%v error=%v", got, err)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			})
			result, err := client.ModifySessionCustomParams(" session ", params)
			if err != nil || result == nil {
				t.Fatalf("result=%+v error=%v", result, err)
			}
			if result.Success != tc.success || result.RequestID != "modify-request" || !strings.HasPrefix(result.ErrorMessage, tc.message) {
				t.Fatalf("unexpected result: %+v", result)
			}
			if tc.success && (result.Code != "OK" || result.Message != "done" || result.HttpStatusCode != 202) {
				t.Fatalf("metadata lost: %+v", result)
			}
			if tc.name == "business failure" && (result.Code != "Denied" || result.Message != "blocked" || result.HttpStatusCode != 409) {
				t.Fatalf("failure metadata lost: %+v", result)
			}
		})
	}
}

func TestSessionCustomParamsModifyThenGetHTTP(t *testing.T) {
	initial := map[string]string{"tenant": "old", "to_remove": "preserved"}
	patch := map[string]string{"tenant": "updated", "new_key": "added"}
	merged := map[string]string{"tenant": "updated", "to_remove": "preserved", "new_key": "added"}
	calls := 0
	client := customParamsTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("Content-Type", "application/json")
		switch calls {
		case 1, 3:
			if r.URL.Query().Get("Authorization") != "Bearer test-key" || !reflect.DeepEqual(r.URL.Query()["SessionToken"], []string{"query-token"}) {
				t.Errorf("unexpected get request: headers=%v query=%v", r.Header, r.URL.Query())
			}
			params := initial
			if calls == 3 {
				// This fixture represents the service's merge contract; it does not
				// verify the behavior of a deployed service.
				params = merged
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"RequestId": "get-request",
				"Success":   true,
				"Data":      map[string]interface{}{"CustomParams": params},
			})
		case 2:
			if err := r.ParseForm(); err != nil {
				t.Error(err)
			}
			if r.PostForm.Get("Authorization") != "Bearer test-key" || r.PostForm.Get("SessionId") != "session" {
				t.Errorf("unexpected modify request: headers=%v form=%v", r.Header, r.PostForm)
			}
			var got map[string]string
			if err := json.Unmarshal([]byte(r.PostForm.Get("CustomParams")), &got); err != nil || !reflect.DeepEqual(got, patch) {
				t.Errorf("expected only supplied patch: custom params=%v error=%v", got, err)
			}
			_, _ = w.Write([]byte(`{"RequestId":"modify-request","Success":true}`))
		default:
			t.Errorf("unexpected request %d", calls)
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	before, err := client.GetSessionCustomParams("query-token")
	if err != nil || before == nil || !before.Success || !reflect.DeepEqual(before.CustomParams, initial) {
		t.Fatalf("initial result=%+v error=%v", before, err)
	}
	result, err := client.ModifySessionCustomParams("session", patch)
	if err != nil || result == nil || !result.Success {
		t.Fatalf("modify result=%+v error=%v", result, err)
	}
	after, err := client.GetSessionCustomParams("query-token")
	if err != nil || after == nil || !after.Success || !reflect.DeepEqual(after.CustomParams, merged) || calls != 3 {
		t.Fatalf("merged result=%+v error=%v calls=%d", after, err, calls)
	}
}

func TestSessionCustomParamsCreateAndCopy(t *testing.T) {
	for _, params := range []map[string]string{nil, {}, {"tenant": "中文 & +"}} {
		t.Run(stringMustJSON(params), func(t *testing.T) {
			calls := 0
			client := customParamsTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				calls++
				if err := r.ParseForm(); err != nil {
					t.Error(err)
				}
				value, present := r.PostForm["CustomParams"]
				if len(params) == 0 {
					if present {
						t.Errorf("empty map sent: %v", value)
					}
				} else {
					var got map[string]string
					if err := json.Unmarshal([]byte(r.PostForm.Get("CustomParams")), &got); err != nil || !reflect.DeepEqual(got, params) {
						t.Errorf("custom params=%v error=%v", got, err)
					}
				}
				w.Header().Set("Content-Type", "application/json")
				// Stop after the create request, avoiding readiness polling.
				_, _ = w.Write([]byte(`{"RequestId":"create-request","Success":false,"Code":"TestStop","Message":"stop"}`))
			})
			create := NewCreateSessionParams()
			if create.WithCustomParams(params) != create {
				t.Fatal("builder must return receiver")
			}
			copy := client.copyCreateSessionParams(create)
			if !reflect.DeepEqual(copy.CustomParams, create.CustomParams) {
				t.Fatalf("copy differs: %+v", copy)
			}
			if params != nil {
				copy.CustomParams["copy-only"] = "value"
				if _, exists := create.CustomParams["copy-only"]; exists {
					t.Fatal("copy aliases original custom params")
				}
			}
			_, _ = client.Create(create)
			if calls != 1 {
				t.Fatalf("create requests=%d", calls)
			}
		})
	}
}

func stringMustJSON(value map[string]string) string {
	data, _ := json.Marshal(value)
	return string(data)
}
