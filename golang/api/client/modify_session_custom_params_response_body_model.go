// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifySessionCustomParamsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	GetCode() *string
	SetCode(v string) *ModifySessionCustomParamsResponseBody
	GetHttpStatusCode() *int32
	SetHttpStatusCode(v int32) *ModifySessionCustomParamsResponseBody
	GetMessage() *string
	SetMessage(v string) *ModifySessionCustomParamsResponseBody
	GetRequestId() *string
	SetRequestId(v string) *ModifySessionCustomParamsResponseBody
	GetSuccess() *bool
	SetSuccess(v bool) *ModifySessionCustomParamsResponseBody
}

type ModifySessionCustomParamsResponseBody struct {
	Code           *string `json:"Code,omitempty" xml:"Code,omitempty"`
	HttpStatusCode *int32  `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	Message        *string `json:"Message,omitempty" xml:"Message,omitempty"`
	RequestId      *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	Success        *bool   `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s ModifySessionCustomParamsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ModifySessionCustomParamsResponseBody) GoString() string {
	return s.String()
}

func (s *ModifySessionCustomParamsResponseBody) GetCode() *string {
	return s.Code
}

func (s *ModifySessionCustomParamsResponseBody) SetCode(v string) *ModifySessionCustomParamsResponseBody {
	s.Code = &v
	return s
}

func (s *ModifySessionCustomParamsResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *ModifySessionCustomParamsResponseBody) SetHttpStatusCode(v int32) *ModifySessionCustomParamsResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *ModifySessionCustomParamsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ModifySessionCustomParamsResponseBody) SetMessage(v string) *ModifySessionCustomParamsResponseBody {
	s.Message = &v
	return s
}

func (s *ModifySessionCustomParamsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ModifySessionCustomParamsResponseBody) SetRequestId(v string) *ModifySessionCustomParamsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ModifySessionCustomParamsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ModifySessionCustomParamsResponseBody) SetSuccess(v bool) *ModifySessionCustomParamsResponseBody {
	s.Success = &v
	return s
}

func (s *ModifySessionCustomParamsResponseBody) Validate() error {
	return dara.Validate(s)
}
