package models

import "crypto/tls"

const (
	EnvLocal   = "local"
	EnvStaging = "staging"
)

type ServiceList struct {
	Name        string
	IsFavourite bool
}

type Service struct {
	Name    string
	Methods []Methods
}

type Methods struct {
	Name       string
	JsonSchema string
	FieldsInfo map[string]FieldInfo
	Headers    []Header
	Url        *Url
	MethodType string
	IsApico    bool
	Env        *string
}

type FavouriteList struct {
	Services []ServiceList
}

type FavouriteService struct {
	ServiceName    string
	MethodName     string
	JsonSchema     string
	FieldsInfo     map[string]FieldInfo
	DefaultHeaders []Header
	MethodType     string
	IsApico        bool
}
type History struct {
	ID                int64
	ServiceName       string
	MethodName        string
	JsonSchema        string
	FieldsInfo        map[string]FieldInfo
	Headers           []Header
	MethodType        string
	IsApico           bool
	Url               string
	Env               string
	StatusCode        int
	ResponseJsonShema string
	ResponseTime      int64
	CreatedAt         string
}

// FieldInfo содержит информацию о полях контракта, необходимо для работы suggester'a
type FieldInfo struct {
	SuggestValues any `json:"suggest_values"`
}

type SuggestStringInfo struct {
	Value       string `json:"value"`
	Description string `json:"description"`
}

type SuggestIntInfo struct {
	Value       int64  `json:"value"`
	Description string `json:"description"`
}

type User struct {
	Login       string
	Cert        *tls.Certificate
	CrtCertPath string
	KeyCertPath string
}

type HttpRequest struct {
	ServiceIndex int64
	MethodIndex  int64
	MethodName   string
	ServiceName  string
	Env          string
	IsApico      bool
	Url          string
	RequestBody  string
	MethodType   string
	Headers      []Header
	FieldsInfo   map[string]FieldInfo
}

type HttpResponse struct {
	JsonSchema   string
	StatusCode   int
	ResponseTime int64
}

type Url struct {
	Local   *string `json:"local,omitempty"`
	Staging *string `json:"staging,omitempty"`
	Prod    *string `json:"prod,omitempty"`
}

type DeployedReleaseInfo struct {
	Name string
}
