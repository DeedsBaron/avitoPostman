package models

type ServiceList struct {
	Name        string
	IsFavourite bool
}

type Service struct {
	Name    string
	Methods []BriefMethods
}

type BriefMethods struct {
	Name       string
	JsonSchema string
	Headers    []Header
	Url        *Url
}

type FavouriteList struct {
	Services []ServiceList
}

type FavouriteService struct {
	ServiceName    string
	BriefMethod    string
	JsonSchema     string
	DefaultHeaders []Header
}

type User struct {
	Login       string
	CrtCertPath string
	KeyCertPath string
}

type HttpRequest struct {
	Url         string
	RequestBody string
	Headers     []string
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
