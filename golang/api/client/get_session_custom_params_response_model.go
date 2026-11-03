// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSessionCustomParamsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetSessionCustomParamsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetSessionCustomParamsResponse
	GetStatusCode() *int32
	SetBody(v *GetSessionCustomParamsResponseBody) *GetSessionCustomParamsResponse
	GetBody() *GetSessionCustomParamsResponseBody
}

type GetSessionCustomParamsResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetSessionCustomParamsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetSessionCustomParamsResponse) String() string {
	return dara.Prettify(s)
}

func (s GetSessionCustomParamsResponse) GoString() string {
	return s.String()
}

func (s *GetSessionCustomParamsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetSessionCustomParamsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetSessionCustomParamsResponse) GetBody() *GetSessionCustomParamsResponseBody {
	return s.Body
}

func (s *GetSessionCustomParamsResponse) SetHeaders(v map[string]*string) *GetSessionCustomParamsResponse {
	s.Headers = v
	return s
}

func (s *GetSessionCustomParamsResponse) SetStatusCode(v int32) *GetSessionCustomParamsResponse {
	s.StatusCode = &v
	return s
}

func (s *GetSessionCustomParamsResponse) SetBody(v *GetSessionCustomParamsResponseBody) *GetSessionCustomParamsResponse {
	s.Body = v
	return s
}

func (s *GetSessionCustomParamsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
