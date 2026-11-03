// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifySessionCustomParamsShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	GetAuthorization() *string
	SetAuthorization(v string) *ModifySessionCustomParamsShrinkRequest
	GetCustomParamsShrink() *string
	SetCustomParamsShrink(v string) *ModifySessionCustomParamsShrinkRequest
	GetSessionId() *string
	SetSessionId(v string) *ModifySessionCustomParamsShrinkRequest
}

type ModifySessionCustomParamsShrinkRequest struct {
	Authorization      *string `json:"Authorization,omitempty" xml:"Authorization,omitempty"`
	CustomParamsShrink *string `json:"CustomParams,omitempty" xml:"CustomParams,omitempty"`
	SessionId          *string `json:"SessionId,omitempty" xml:"SessionId,omitempty"`
}

func (s ModifySessionCustomParamsShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifySessionCustomParamsShrinkRequest) GoString() string {
	return s.String()
}

func (s *ModifySessionCustomParamsShrinkRequest) GetAuthorization() *string {
	return s.Authorization
}

func (s *ModifySessionCustomParamsShrinkRequest) SetAuthorization(v string) *ModifySessionCustomParamsShrinkRequest {
	s.Authorization = &v
	return s
}

func (s *ModifySessionCustomParamsShrinkRequest) GetCustomParamsShrink() *string {
	return s.CustomParamsShrink
}

func (s *ModifySessionCustomParamsShrinkRequest) SetCustomParamsShrink(v string) *ModifySessionCustomParamsShrinkRequest {
	s.CustomParamsShrink = &v
	return s
}

func (s *ModifySessionCustomParamsShrinkRequest) GetSessionId() *string {
	return s.SessionId
}

func (s *ModifySessionCustomParamsShrinkRequest) SetSessionId(v string) *ModifySessionCustomParamsShrinkRequest {
	s.SessionId = &v
	return s
}

func (s *ModifySessionCustomParamsShrinkRequest) Validate() error {
	return dara.Validate(s)
}
