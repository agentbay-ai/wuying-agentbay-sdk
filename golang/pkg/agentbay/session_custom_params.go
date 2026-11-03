package agentbay

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/alibabacloud-go/tea/dara"
	"github.com/alibabacloud-go/tea/tea"
	mcp "github.com/aliyun/wuying-agentbay-sdk/golang/api/client"
	"github.com/aliyun/wuying-agentbay-sdk/golang/pkg/agentbay/models"
)

// SessionCustomParamsResult contains custom parameters and the resolved session identity.
type SessionCustomParamsResult struct {
	models.ApiResponse
	Success      bool
	ErrorMessage string
	CustomParams map[string]string
	SessionID    string
	InstanceID   string
	RegionID     string
}

// OperationResult contains the status and diagnostics of a session parameter update.
type OperationResult struct {
	models.ApiResponse
	Success        bool
	Code           string
	Message        string
	ErrorMessage   string
	HttpStatusCode int32
}

// GetSessionCustomParams queries the custom parameters bound to a session token.
// It can be used to recover session information without an existing Session object.
// Failures are reported through the result's Success and ErrorMessage fields.
func (a *AgentBay) GetSessionCustomParams(sessionToken string) (*SessionCustomParamsResult, error) {
	if strings.TrimSpace(sessionToken) == "" {
		return &SessionCustomParamsResult{
			CustomParams: make(map[string]string),
			ErrorMessage: "session_token is required",
		}, nil
	}
	return a.getSessionCustomParams(sessionToken, "Failed to get session custom params")
}

// GetCustomParams queries custom parameters using the sessionToken argument.
// The token must be accepted by the GetSessionCustomParams API and is supplied
// separately from the token returned when creating the session.
// Failures are reported through the result's Success and ErrorMessage fields.
func (s *Session) GetCustomParams(sessionToken string) (*SessionCustomParamsResult, error) {
	return s.AgentBay.GetSessionCustomParams(sessionToken)
}

func (a *AgentBay) getSessionCustomParams(sessionToken, failureMessage string) (*SessionCustomParamsResult, error) {
	result := &SessionCustomParamsResult{CustomParams: make(map[string]string)}
	request := &mcp.GetSessionCustomParamsRequest{
		Authorization: tea.String("Bearer " + a.APIKey),
		SessionToken:  tea.String(sessionToken),
	}
	logAPICall("GetSessionCustomParams", "")
	response, err := a.Client.GetSessionCustomParams(request)
	result.RequestID = models.ExtractRequestID(response)
	if err != nil {
		if result.RequestID == "" {
			result.RequestID = customParamsErrorRequestID(err)
		}
		result.ErrorMessage = fmt.Sprintf("%s: %v", failureMessage, err)
		logOperationError("GetSessionCustomParams", result.ErrorMessage, true, result.RequestID)
		return result, nil
	}
	if response == nil || response.Body == nil {
		result.ErrorMessage = "Invalid response from GetSessionCustomParams API"
		return result, nil
	}
	body := response.Body
	result.Success = tea.BoolValue(body.Success)
	if !result.Success {
		message := "Unknown error"
		if body.Message != nil {
			message = *body.Message
		}
		result.ErrorMessage = message
		if code := tea.StringValue(body.Code); code != "" {
			result.ErrorMessage = fmt.Sprintf("[%s] %s", code, message)
		}
		logOperationError("GetSessionCustomParams", result.ErrorMessage, false, result.RequestID)
		return result, nil
	}
	if data := body.Data; data != nil {
		for key, value := range data.CustomParams {
			result.CustomParams[key] = tea.StringValue(value)
		}
		result.SessionID = tea.StringValue(data.SessionId)
		result.InstanceID = tea.StringValue(data.InstanceId)
		result.RegionID = tea.StringValue(data.RegionId)
	}
	logAPIResponseWithDetails("GetSessionCustomParams", result.RequestID, true, nil, "")
	return result, nil
}

// ModifySessionCustomParams updates existing custom parameter values and adds new keys.
// Existing keys omitted from customParams are preserved.
// For example, updating {"tenant":"old","to_remove":"keep"} with
// {"tenant":"new","new_key":"value"} preserves "to_remove", updates "tenant",
// and adds "new_key".
// The session ID, map, and each value must be non-empty. Values are sent as-is.
// Failures are reported through the result's Success and ErrorMessage fields.
func (a *AgentBay) ModifySessionCustomParams(sessionID string, customParams map[string]string) (*OperationResult, error) {
	result := &OperationResult{}
	if strings.TrimSpace(sessionID) == "" {
		result.ErrorMessage = "session_id is required"
		return result, nil
	}
	if len(customParams) == 0 {
		result.ErrorMessage = "custom_params is required"
		return result, nil
	}
	params := make(map[string]*string, len(customParams))
	for key, value := range customParams {
		if strings.TrimSpace(value) == "" {
			result.ErrorMessage = "custom_params value is required for key: " + key
			return result, nil
		}
		params[key] = tea.String(value)
	}
	request := &mcp.ModifySessionCustomParamsRequest{
		Authorization: tea.String("Bearer " + a.APIKey),
		SessionId:     tea.String(sessionID),
		CustomParams:  params,
	}
	logAPICall("ModifySessionCustomParams", fmt.Sprintf("SessionId=%s", sessionID))
	response, err := a.Client.ModifySessionCustomParams(request)
	result.RequestID = models.ExtractRequestID(response)
	if err != nil {
		if result.RequestID == "" {
			result.RequestID = customParamsErrorRequestID(err)
		}
		result.ErrorMessage = fmt.Sprintf("Failed to modify session custom params: %v", err)
		logOperationError("ModifySessionCustomParams", result.ErrorMessage, true, result.RequestID)
		return result, nil
	}
	if response == nil || response.Body == nil {
		result.ErrorMessage = "Invalid response from ModifySessionCustomParams API"
		return result, nil
	}
	body := response.Body
	result.Success = tea.BoolValue(body.Success)
	result.Code = tea.StringValue(body.Code)
	result.Message = tea.StringValue(body.Message)
	result.HttpStatusCode = tea.Int32Value(body.HttpStatusCode)
	if !result.Success {
		result.ErrorMessage = result.Message
		if result.ErrorMessage == "" {
			result.ErrorMessage = "Unknown error"
		}
		if result.Code != "" {
			result.ErrorMessage = fmt.Sprintf("[%s] %s", result.Code, result.ErrorMessage)
		}
		logOperationError("ModifySessionCustomParams", result.ErrorMessage, false, result.RequestID)
		return result, nil
	}
	logAPIResponseWithDetails("ModifySessionCustomParams", result.RequestID, true, nil, "")
	return result, nil
}

// customParamsErrorRequestID preserves diagnostics when OpenAPI returns an error
// instead of a response. Tea errors encode their response data as JSON.
func customParamsErrorRequestID(err error) string {
	var requestError interface{ GetRequestId() *string }
	if errors.As(err, &requestError) {
		if requestID := tea.StringValue(requestError.GetRequestId()); requestID != "" {
			return requestID
		}
	}
	var data *string
	var teaError *tea.SDKError
	var daraError *dara.SDKError
	var responseError dara.ResponseError
	switch {
	case errors.As(err, &teaError):
		data = teaError.Data
	case errors.As(err, &daraError):
		data = daraError.Data
	case errors.As(err, &responseError):
		requestID, _ := responseError.GetData()["RequestId"].(string)
		return requestID
	}
	if data == nil {
		return ""
	}
	var body struct {
		RequestID string `json:"RequestId"`
	}
	if json.Unmarshal([]byte(*data), &body) != nil {
		return ""
	}
	return body.RequestID
}
