// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSessionCustomParamsRequest interface {
	dara.Model
	String() string
	GoString() string
	GetAuthorization() *string
	SetAuthorization(v string) *GetSessionCustomParamsRequest
	GetSessionToken() *string
	SetSessionToken(v string) *GetSessionCustomParamsRequest
}

type GetSessionCustomParamsRequest struct {
	Authorization *string `json:"Authorization,omitempty" xml:"Authorization,omitempty"`
	SessionToken  *string `json:"SessionToken,omitempty" xml:"SessionToken,omitempty"`
}

func (s GetSessionCustomParamsRequest) String() string {
	return dara.Prettify(s)
}

func (s GetSessionCustomParamsRequest) GoString() string {
	return s.String()
}

func (s *GetSessionCustomParamsRequest) GetAuthorization() *string {
	return s.Authorization
}

func (s *GetSessionCustomParamsRequest) SetAuthorization(v string) *GetSessionCustomParamsRequest {
	s.Authorization = &v
	return s
}

func (s *GetSessionCustomParamsRequest) GetSessionToken() *string {
	return s.SessionToken
}

func (s *GetSessionCustomParamsRequest) SetSessionToken(v string) *GetSessionCustomParamsRequest {
	s.SessionToken = &v
	return s
}

func (s *GetSessionCustomParamsRequest) Validate() error {
	return dara.Validate(s)
}
