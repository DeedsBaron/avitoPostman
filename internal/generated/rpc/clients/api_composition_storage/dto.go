// Code generated - DO NOT EDIT.
package api_composition_storage

type GetServiceSchemaIn struct {
	AppName string `json:"appName"` // i.e. layout
}

func (s *GetServiceSchemaIn) GetAppName() string      { return s.AppName }
func (s *GetServiceSchemaIn) SetAppName(value string) { s.AppName = value }

type GetServiceSchemaOut struct {
	ServiceSchema *ServiceSchema `json:"serviceSchema,omitempty"`
}

func (s *GetServiceSchemaOut) GetServiceSchema() *ServiceSchema      { return s.ServiceSchema }
func (s *GetServiceSchemaOut) SetServiceSchema(value *ServiceSchema) { s.ServiceSchema = value }

type ServiceSchema struct {
	Schema map[string][]byte `json:"schema"` // fs (absolute file path -> content), file "/schema.yaml" must be in root
}

func (s *ServiceSchema) GetSchema() map[string][]byte      { return s.Schema }
func (s *ServiceSchema) SetSchema(value map[string][]byte) { s.Schema = value }
