package models

const (
	HeaderNameContentType = "Content-type"
	HeaderNameXSource     = "X-Source"

	HeaderValueApplicationJSON = "application/json"
)

type Header struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}
