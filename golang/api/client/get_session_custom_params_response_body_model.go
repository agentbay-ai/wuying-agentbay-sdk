// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSessionCustomParamsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	GetCode() *string
	SetCode(v string) *GetSessionCustomParamsResponseBody
	GetData() *GetSessionCustomParamsResponseBodyData
	SetData(v *GetSessionCustomParamsResponseBodyData) *GetSessionCustomParamsResponseBody
	GetHttpStatusCode() *int32
	SetHttpStatusCode(v int32) *GetSessionCustomParamsResponseBody
	GetMessage() *string
	SetMessage(v string) *GetSessionCustomParamsResponseBody
	GetRequestId() *string
	SetRequestId(v string) *GetSessionCustomParamsResponseBody
	GetSuccess() *bool
	SetSuccess(v bool) *GetSessionCustomParamsResponseBody
}

type GetSessionCustomParamsResponseBody struct {
	Code           *string                                 `json:"Code,omitempty" xml:"Code,omitempty"`
	Data           *GetSessionCustomParamsResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	HttpStatusCode *int32                                  `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	Message        *string                                 `json:"Message,omitempty" xml:"Message,omitempty"`
	RequestId      *string                                 `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	Success        *bool                                   `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s GetSessionCustomParamsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetSessionCustomParamsResponseBody) GoString() string {
	return s.String()
}

func (s *GetSessionCustomParamsResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetSessionCustomParamsResponseBody) SetCode(v string) *GetSessionCustomParamsResponseBody {
	s.Code = &v
	return s
}

func (s *GetSessionCustomParamsResponseBody) GetData() *GetSessionCustomParamsResponseBodyData {
	return s.Data
}

func (s *GetSessionCustomParamsResponseBody) SetData(v *GetSessionCustomParamsResponseBodyData) *GetSessionCustomParamsResponseBody {
	s.Data = v
	return s
}

func (s *GetSessionCustomParamsResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetSessionCustomParamsResponseBody) SetHttpStatusCode(v int32) *GetSessionCustomParamsResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetSessionCustomParamsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetSessionCustomParamsResponseBody) SetMessage(v string) *GetSessionCustomParamsResponseBody {
	s.Message = &v
	return s
}

func (s *GetSessionCustomParamsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetSessionCustomParamsResponseBody) SetRequestId(v string) *GetSessionCustomParamsResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetSessionCustomParamsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetSessionCustomParamsResponseBody) SetSuccess(v bool) *GetSessionCustomParamsResponseBody {
	s.Success = &v
	return s
}

func (s *GetSessionCustomParamsResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetSessionCustomParamsResponseBodyData struct {
	CustomParams map[string]*string `json:"CustomParams,omitempty" xml:"CustomParams,omitempty"`
	InstanceId   *string            `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	RegionId     *string            `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	SessionId    *string            `json:"SessionId,omitempty" xml:"SessionId,omitempty"`
}

func (s GetSessionCustomParamsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetSessionCustomParamsResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetSessionCustomParamsResponseBodyData) GetCustomParams() map[string]*string {
	return s.CustomParams
}

func (s *GetSessionCustomParamsResponseBodyData) SetCustomParams(v map[string]*string) *GetSessionCustomParamsResponseBodyData {
	s.CustomParams = v
	return s
}

func (s *GetSessionCustomParamsResponseBodyData) GetInstanceId() *string {
	return s.InstanceId
}

func (s *GetSessionCustomParamsResponseBodyData) SetInstanceId(v string) *GetSessionCustomParamsResponseBodyData {
	s.InstanceId = &v
	return s
}

func (s *GetSessionCustomParamsResponseBodyData) GetRegionId() *string {
	return s.RegionId
}

func (s *GetSessionCustomParamsResponseBodyData) SetRegionId(v string) *GetSessionCustomParamsResponseBodyData {
	s.RegionId = &v
	return s
}

func (s *GetSessionCustomParamsResponseBodyData) GetSessionId() *string {
	return s.SessionId
}

func (s *GetSessionCustomParamsResponseBodyData) SetSessionId(v string) *GetSessionCustomParamsResponseBodyData {
	s.SessionId = &v
	return s
}

func (s *GetSessionCustomParamsResponseBodyData) Validate() error {
	return dara.Validate(s)
}
