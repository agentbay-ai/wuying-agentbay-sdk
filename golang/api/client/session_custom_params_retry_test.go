package client

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	openapiutil "github.com/alibabacloud-go/darabonba-openapi/v2/utils"
	"github.com/alibabacloud-go/tea/dara"
)

func TestSessionCustomParamsDefaultRetry(t *testing.T) {
	apis := []struct {
		name     string
		attempts int
		call     func(*Client) error
	}{
		{"Get", 8, func(c *Client) error {
			_, err := c.GetSessionCustomParams(&GetSessionCustomParamsRequest{SessionToken: dara.String("token")})
			return err
		}},
		{"Modify", 3, func(c *Client) error {
			_, err := c.ModifySessionCustomParams(&ModifySessionCustomParamsRequest{SessionId: dara.String("session"), CustomParams: map[string]*string{"key": dara.String("value")}})
			return err
		}},
	}
	for _, api := range apis {
		for _, scenario := range []struct {
			name            string
			status          int
			failures        int
			wantAttempts    int
			wantError       bool
			explicitOptions bool
		}{
			{"server error then success", 503, 1, 2, false, false},
			{"rate limited then success", 429, 1, 2, false, false},
			{"server error exhausted", 503, 100, api.attempts, true, false},
			{"forbidden", 403, 100, 1, true, false},
			{"explicit retries disabled", 503, 100, 1, true, true},
			{"explicit custom retries", 503, 100, 2, true, true},
		} {
			t.Run(api.name+"/"+scenario.name, func(t *testing.T) {
				var calls atomic.Int32
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "application/json")
					attempt := int(calls.Add(1))
					wantHeader := ""
					if attempt == 1 {
						wantHeader = "single-use"
					}
					if got := r.Header.Get("X-Test-Rpc-Once"); got != wantHeader {
						t.Errorf("request %d RPC header = %q, want %q", attempt, got, wantHeader)
					}
					if r.URL.Query().Get("Action") != "GetSession" && attempt <= scenario.failures {
						w.WriteHeader(scenario.status)
						fmt.Fprint(w, `{"Code":"TestFailure","Message":"failure","RequestId":"request"}`)
						return
					}
					fmt.Fprint(w, `{"Success":true,"RequestId":"request","Data":{"SessionId":"session"}}`)
				}))
				defer server.Close()
				config := &openapiutil.Config{Endpoint: dara.String(strings.TrimPrefix(server.URL, "http://")), Protocol: dara.String("HTTP"), RegionId: dara.String("cn-hangzhou")}
				if scenario.explicitOptions {
					config.RetryOptions = &dara.RetryOptions{Retryable: false}
				}
				if scenario.name == "explicit custom retries" {
					config.RetryOptions = &dara.RetryOptions{
						Retryable: true,
						RetryCondition: []*dara.RetryCondition{{
							ErrorCode: []string{"TestFailure"}, MaxAttempts: 2,
							Backoff: &dara.FixedBackoffPolicy{Period: 0},
						}},
					}
				}
				c, err := NewClient(config)
				if err != nil {
					t.Fatal(err)
				}
				originalRetryOptions := c.RetryOptions
				originalDisableSDKError := c.Client.DisableSDKError
				if err := c.SetRpcHeaders(map[string]*string{"X-Test-Rpc-Once": dara.String("single-use")}); err != nil {
					t.Fatal(err)
				}
				err = api.call(c)
				if (err != nil) != scenario.wantError {
					t.Fatalf("error = %v, wantError %v", err, scenario.wantError)
				}
				if got := int(calls.Load()); got != scenario.wantAttempts {
					t.Fatalf("HTTP attempts = %d, want %d", got, scenario.wantAttempts)
				}
				if c.RetryOptions != originalRetryOptions || c.Client.DisableSDKError != originalDisableSDKError {
					t.Fatal("shared client configuration changed")
				}
				if originalRetryOptions != nil && originalRetryOptions.Retryable != (scenario.name == "explicit custom retries") {
					t.Fatal("explicit retry options changed")
				}
				if c.Headers != nil {
					t.Fatal("single-use RPC headers were not consumed on the original client")
				}
				if _, err := c.GetSession(&GetSessionRequest{SessionId: dara.String("session")}); err != nil {
					t.Fatalf("subsequent GetSession failed: %v", err)
				}
				if got := int(calls.Load()); got != scenario.wantAttempts+1 {
					t.Fatalf("HTTP attempts after GetSession = %d, want %d", got, scenario.wantAttempts+1)
				}
			})
		}
	}
}
