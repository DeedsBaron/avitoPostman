// Code generated - DO NOT EDIT.
package atlas

type ServicesSelector struct {
	Names   *[]string `json:"names,omitempty"`
	Owners  *[]string `json:"owners,omitempty"`
	Units   *[]string `json:"units,omitempty"`
	Tags    *[]string `json:"tags,omitempty"`
	Deleted *bool     `json:"deleted,omitempty"` // вернуть только удаленные сервисы, по-умолчанию false
}

func (s *ServicesSelector) GetNames() *[]string       { return s.Names }
func (s *ServicesSelector) SetNames(value *[]string)  { s.Names = value }
func (s *ServicesSelector) GetOwners() *[]string      { return s.Owners }
func (s *ServicesSelector) SetOwners(value *[]string) { s.Owners = value }
func (s *ServicesSelector) GetUnits() *[]string       { return s.Units }
func (s *ServicesSelector) SetUnits(value *[]string)  { s.Units = value }
func (s *ServicesSelector) GetTags() *[]string        { return s.Tags }
func (s *ServicesSelector) SetTags(value *[]string)   { s.Tags = value }
func (s *ServicesSelector) GetDeleted() *bool         { return s.Deleted }
func (s *ServicesSelector) SetDeleted(value *bool)    { s.Deleted = value }

type Services struct {
	Services *[]Service `json:"services,omitempty"`
}

func (s *Services) GetServices() *[]Service      { return s.Services }
func (s *Services) SetServices(value *[]Service) { s.Services = value }

type Service struct {
	Id        *string `json:"id,omitempty"`        // не завязывайтесь на этот id
	Deleted   bool    `json:"deleted"`             // Сервис удален
	Name      string  `json:"name"`                // имя сервиса
	ShortName *string `json:"shortName,omitempty"` // имя сервиса без префикса
}

func (s *Service) GetId() *string             { return s.Id }
func (s *Service) SetId(value *string)        { s.Id = value }
func (s *Service) GetDeleted() bool           { return s.Deleted }
func (s *Service) SetDeleted(value bool)      { s.Deleted = value }
func (s *Service) GetName() string            { return s.Name }
func (s *Service) SetName(value string)       { s.Name = value }
func (s *Service) GetShortName() *string      { return s.ShortName }
func (s *Service) SetShortName(value *string) { s.ShortName = value }
