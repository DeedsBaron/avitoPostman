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
	Headers    []Header
	Url        *Url
	MethodType string
	IsApico    bool
}

type FavouriteList struct {
	Services []ServiceList
}

type FavouriteService struct {
	ServiceName    string
	MethodName     string
	JsonSchema     string
	DefaultHeaders []Header
	MethodType     string
	IsApico        bool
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
