// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifySessionCustomParamsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ModifySessionCustomParamsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ModifySessionCustomParamsResponse
	GetStatusCode() *int32
	SetBody(v *ModifySessionCustomParamsResponseBody) *ModifySessionCustomParamsResponse
	GetBody() *ModifySessionCustomParamsResponseBody
}

type ModifySessionCustomParamsResponse struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ModifySessionCustomParamsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ModifySessionCustomParamsResponse) String() string {
	return dara.Prettify(s)
}

func (s ModifySessionCustomParamsResponse) GoString() string {
	return s.String()
}

func (s *ModifySessionCustomParamsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ModifySessionCustomParamsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ModifySessionCustomParamsResponse) GetBody() *ModifySessionCustomParamsResponseBody {
	return s.Body
}

func (s *ModifySessionCustomParamsResponse) SetHeaders(v map[string]*string) *ModifySessionCustomParamsResponse {
	s.Headers = v
	return s
}

func (s *ModifySessionCustomParamsResponse) SetStatusCode(v int32) *ModifySessionCustomParamsResponse {
	s.StatusCode = &v
	return s
}

func (s *ModifySessionCustomParamsResponse) SetBody(v *ModifySessionCustomParamsResponseBody) *ModifySessionCustomParamsResponse {
	s.Body = v
	return s
}

func (s *ModifySessionCustomParamsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
