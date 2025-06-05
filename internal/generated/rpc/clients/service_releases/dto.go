// Code generated - DO NOT EDIT.
package service_releases

type FindIn struct {
	ServiceName             *string   `json:"service_name,omitempty"`
	ServiceNames            *[]string `json:"service_names,omitempty"`
	ReleaseName             *string   `json:"release_name,omitempty"`
	ReleaseVersion          *int64    `json:"release_version,omitempty"`
	Environment             *string   `json:"environment,omitempty"`
	CustomReleaseNameSuffix *string   `json:"custom_release_name_suffix,omitempty"`
	DeployStrategy          *string   `json:"deploy_strategy,omitempty"`
	Releaser                *string   `json:"releaser,omitempty"`
	Issues                  *[]string `json:"issues,omitempty"`
	Status                  *string   `json:"status,omitempty"`
	Statuses                *[]string `json:"statuses,omitempty"`
	Limit                   *int64    `json:"limit,omitempty"`
	Offset                  *int64    `json:"offset,omitempty"`
	TimeOffset              *string   `json:"time_offset,omitempty"` // фильтр по временным рамкам от time.Now() до time.Now() - time_offset. Формат -- Duration string, например, "300ms", "1.5h" or "2h45m"
	SortBy                  *[]string `json:"sort_by,omitempty"`
	FromDate                *string   `json:"from_date,omitempty"` // включительно начиная с (RFC3339 format). Не может быть использовано с time_offset
	ToDate                  *string   `json:"to_date,omitempty"`   // включительно до (RFC3339 format). Не может быть использовано с time_offset
	Region                  *string   `json:"region,omitempty"`
}

func (s *FindIn) GetServiceName() *string                  { return s.ServiceName }
func (s *FindIn) SetServiceName(value *string)             { s.ServiceName = value }
func (s *FindIn) GetServiceNames() *[]string               { return s.ServiceNames }
func (s *FindIn) SetServiceNames(value *[]string)          { s.ServiceNames = value }
func (s *FindIn) GetReleaseName() *string                  { return s.ReleaseName }
func (s *FindIn) SetReleaseName(value *string)             { s.ReleaseName = value }
func (s *FindIn) GetReleaseVersion() *int64                { return s.ReleaseVersion }
func (s *FindIn) SetReleaseVersion(value *int64)           { s.ReleaseVersion = value }
func (s *FindIn) GetEnvironment() *string                  { return s.Environment }
func (s *FindIn) SetEnvironment(value *string)             { s.Environment = value }
func (s *FindIn) GetCustomReleaseNameSuffix() *string      { return s.CustomReleaseNameSuffix }
func (s *FindIn) SetCustomReleaseNameSuffix(value *string) { s.CustomReleaseNameSuffix = value }
func (s *FindIn) GetDeployStrategy() *string               { return s.DeployStrategy }
func (s *FindIn) SetDeployStrategy(value *string)          { s.DeployStrategy = value }
func (s *FindIn) GetReleaser() *string                     { return s.Releaser }
func (s *FindIn) SetReleaser(value *string)                { s.Releaser = value }
func (s *FindIn) GetIssues() *[]string                     { return s.Issues }
func (s *FindIn) SetIssues(value *[]string)                { s.Issues = value }
func (s *FindIn) GetStatus() *string                       { return s.Status }
func (s *FindIn) SetStatus(value *string)                  { s.Status = value }
func (s *FindIn) GetStatuses() *[]string                   { return s.Statuses }
func (s *FindIn) SetStatuses(value *[]string)              { s.Statuses = value }
func (s *FindIn) GetLimit() *int64                         { return s.Limit }
func (s *FindIn) SetLimit(value *int64)                    { s.Limit = value }
func (s *FindIn) GetOffset() *int64                        { return s.Offset }
func (s *FindIn) SetOffset(value *int64)                   { s.Offset = value }
func (s *FindIn) GetTimeOffset() *string                   { return s.TimeOffset }
func (s *FindIn) SetTimeOffset(value *string)              { s.TimeOffset = value }
func (s *FindIn) GetSortBy() *[]string                     { return s.SortBy }
func (s *FindIn) SetSortBy(value *[]string)                { s.SortBy = value }
func (s *FindIn) GetFromDate() *string                     { return s.FromDate }
func (s *FindIn) SetFromDate(value *string)                { s.FromDate = value }
func (s *FindIn) GetToDate() *string                       { return s.ToDate }
func (s *FindIn) SetToDate(value *string)                  { s.ToDate = value }
func (s *FindIn) GetRegion() *string                       { return s.Region }
func (s *FindIn) SetRegion(value *string)                  { s.Region = value }

type Releases struct {
	ReleaseList []Release `json:"release_list"`
	Total       int64     `json:"total"`
}

func (s *Releases) GetReleaseList() []Release      { return s.ReleaseList }
func (s *Releases) SetReleaseList(value []Release) { s.ReleaseList = value }
func (s *Releases) GetTotal() int64                { return s.Total }
func (s *Releases) SetTotal(value int64)           { s.Total = value }

type Release struct {
	CustomReleaseOptions CustomReleaseOptions `json:"custom_release_options"`
}

func (s *Release) GetCustomReleaseOptions() CustomReleaseOptions      { return s.CustomReleaseOptions }
func (s *Release) SetCustomReleaseOptions(value CustomReleaseOptions) { s.CustomReleaseOptions = value }

type CustomReleaseOptions struct {
	NameSuffix         string                     `json:"name_suffix"`                    // название кастомного релиза и суффикс имени релиза
	TtlMinutes         int64                      `json:"ttl_minutes"`                    // по истечении времени жизни релиз удаляется из кластеров
	IngressPathSuffix  *string                    `json:"ingress_path_suffix,omitempty"`  // используется как суффикс для path в ingress, если в apptoml не указан host. например staging.k.avito.ru/service-wordcounter-foobar
	IngressHostPrefix  *string                    `json:"ingress_host_prefix,omitempty"`  // используется как префикс для host в ingress, если в apptoml указан host. например, foobar-wordcounter.k.avito.ru
	UseMainReleaseDb   *bool                      `json:"use_main_release_db,omitempty"`  // если true, манифесты для баз не будут созданы. в контейнеры приложения будут добавлены доступы до баз основного релиза
	Dependencies       *[]CustomReleaseDependency `json:"dependencies,omitempty"`         // переопределение зависимостей релиза
	EnableDatabusRoute *bool                      `json:"enable_databus_route,omitempty"` // проставить в контейнеры переменную SERVICE_DATA_BUS_ROUTE со значением <name_suffix> для включения асинхронного роутинга сообщений
	SeparateToggles    *bool                      `json:"separate_toggles,omitempty"`     // поднять отдельный независимый сервис тогглов для данного релиза
	Preset             *string                    `json:"preset,omitempty"`               // название используемого пресета, т.е. набора переопределений конфигураций (например, system_tests)
}

func (s *CustomReleaseOptions) GetNameSuffix() string                       { return s.NameSuffix }
func (s *CustomReleaseOptions) SetNameSuffix(value string)                  { s.NameSuffix = value }
func (s *CustomReleaseOptions) GetTtlMinutes() int64                        { return s.TtlMinutes }
func (s *CustomReleaseOptions) SetTtlMinutes(value int64)                   { s.TtlMinutes = value }
func (s *CustomReleaseOptions) GetIngressPathSuffix() *string               { return s.IngressPathSuffix }
func (s *CustomReleaseOptions) SetIngressPathSuffix(value *string)          { s.IngressPathSuffix = value }
func (s *CustomReleaseOptions) GetIngressHostPrefix() *string               { return s.IngressHostPrefix }
func (s *CustomReleaseOptions) SetIngressHostPrefix(value *string)          { s.IngressHostPrefix = value }
func (s *CustomReleaseOptions) GetUseMainReleaseDb() *bool                  { return s.UseMainReleaseDb }
func (s *CustomReleaseOptions) SetUseMainReleaseDb(value *bool)             { s.UseMainReleaseDb = value }
func (s *CustomReleaseOptions) GetDependencies() *[]CustomReleaseDependency { return s.Dependencies }
func (s *CustomReleaseOptions) SetDependencies(value *[]CustomReleaseDependency) {
	s.Dependencies = value
}
func (s *CustomReleaseOptions) GetEnableDatabusRoute() *bool      { return s.EnableDatabusRoute }
func (s *CustomReleaseOptions) SetEnableDatabusRoute(value *bool) { s.EnableDatabusRoute = value }
func (s *CustomReleaseOptions) GetSeparateToggles() *bool         { return s.SeparateToggles }
func (s *CustomReleaseOptions) SetSeparateToggles(value *bool)    { s.SeparateToggles = value }
func (s *CustomReleaseOptions) GetPreset() *string                { return s.Preset }
func (s *CustomReleaseOptions) SetPreset(value *string)           { s.Preset = value }

type CustomReleaseDependency struct {
	ServiceName string `json:"service_name"` // название сервиса зависимости
	NameSuffix  string `json:"name_suffix"`  // название кастомного релиза зависимости
}

func (s *CustomReleaseDependency) GetServiceName() string      { return s.ServiceName }
func (s *CustomReleaseDependency) SetServiceName(value string) { s.ServiceName = value }
func (s *CustomReleaseDependency) GetNameSuffix() string       { return s.NameSuffix }
func (s *CustomReleaseDependency) SetNameSuffix(value string)  { s.NameSuffix = value }
