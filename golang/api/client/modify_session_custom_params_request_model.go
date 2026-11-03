// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifySessionCustomParamsRequest interface {
	dara.Model
	String() string
	GoString() string
	GetAuthorization() *string
	SetAuthorization(v string) *ModifySessionCustomParamsRequest
	GetCustomParams() map[string]*string
	SetCustomParams(v map[string]*string) *ModifySessionCustomParamsRequest
	GetSessionId() *string
	SetSessionId(v string) *ModifySessionCustomParamsRequest
}

type ModifySessionCustomParamsRequest struct {
	Authorization *string            `json:"Authorization,omitempty" xml:"Authorization,omitempty"`
	CustomParams  map[string]*string `json:"CustomParams,omitempty" xml:"CustomParams,omitempty"`
	SessionId     *string            `json:"SessionId,omitempty" xml:"SessionId,omitempty"`
}

func (s ModifySessionCustomParamsRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifySessionCustomParamsRequest) GoString() string {
	return s.String()
}

func (s *ModifySessionCustomParamsRequest) GetAuthorization() *string {
	return s.Authorization
}

func (s *ModifySessionCustomParamsRequest) SetAuthorization(v string) *ModifySessionCustomParamsRequest {
	s.Authorization = &v
	return s
}

func (s *ModifySessionCustomParamsRequest) GetCustomParams() map[string]*string {
	return s.CustomParams
}

func (s *ModifySessionCustomParamsRequest) SetCustomParams(v map[string]*string) *ModifySessionCustomParamsRequest {
	s.CustomParams = v
	return s
}

func (s *ModifySessionCustomParamsRequest) GetSessionId() *string {
	return s.SessionId
}

func (s *ModifySessionCustomParamsRequest) SetSessionId(v string) *ModifySessionCustomParamsRequest {
	s.SessionId = &v
	return s
}

func (s *ModifySessionCustomParamsRequest) Validate() error {
	return dara.Validate(s)
}
