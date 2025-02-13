package models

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
	CrtCertPath string
	KeyCertPath string
}

type HttpRequest struct {
	Url         string
	RequestBody string
	MethodType  string
	Headers     []Header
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
