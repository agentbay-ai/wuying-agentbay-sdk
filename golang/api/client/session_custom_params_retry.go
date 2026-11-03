package client

import (
	"errors"
	"net"
	"time"

	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	"github.com/alibabacloud-go/tea/dara"
)

// The pinned OpenAPI runtime ignores RuntimeOptions.Autoretry/MaxAttempts and
// creates response errors without names, so its name-based retry rules cannot
// implement these API defaults. Keep this compatibility fallback request-local.
func sessionCustomParamsWithDefaultRetry[T any](client *Client, maxAttempts int, call func(*Client) (T, error)) (result T, err error) {
	if client.RetryOptions != nil {
		return call(client)
	}
	requestClient := *client
	// RPC headers are single-use state. Consume them on the original client so
	// that neither subsequent retries nor later APIs can reuse the first headers.
	requestClient.Headers, err = client.GetRpcHeaders()
	if err != nil {
		return result, err
	}
	requestClient.Client.DisableSDKError = dara.Bool(true)
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		result, err = call(&requestClient)
		if err == nil || !isSessionCustomParamsRetryable(err) || attempt == maxAttempts {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if !dara.BoolValue(client.Client.DisableSDKError) {
		err = dara.TeaSDKError(err)
	}
	return result, err
}

func isSessionCustomParamsRetryable(err error) bool {
	var serverError *openapi.ServerError
	var throttlingError *openapi.ThrottlingError
	var clientError *openapi.ClientError
	var networkError net.Error
	return errors.As(err, &serverError) || errors.As(err, &throttlingError) ||
		(errors.As(err, &clientError) && dara.IntValue(clientError.StatusCode) == 429) ||
		errors.As(err, &networkError)
}
