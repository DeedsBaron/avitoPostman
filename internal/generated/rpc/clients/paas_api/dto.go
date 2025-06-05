// Code generated - DO NOT EDIT.
package paas_api

type ListBriefEventsIn struct {
	Token string `json:"token"`
}

func (s *ListBriefEventsIn) GetToken() string      { return s.Token }
func (s *ListBriefEventsIn) SetToken(value string) { s.Token = value }

type ListBriefEventsOut struct {
	Result *ListBriefEventsOutResult `json:"result,omitempty"`
	Error  *Error                    `json:"error,omitempty"`
}

func (s *ListBriefEventsOut) GetResult() *ListBriefEventsOutResult      { return s.Result }
func (s *ListBriefEventsOut) SetResult(value *ListBriefEventsOutResult) { s.Result = value }
func (s *ListBriefEventsOut) GetError() *Error                          { return s.Error }
func (s *ListBriefEventsOut) SetError(value *Error)                     { s.Error = value }

type ListBriefEventsOutResult struct {
	Events []BriefEventDescription `json:"events"`
}

func (s *ListBriefEventsOutResult) GetEvents() []BriefEventDescription      { return s.Events }
func (s *ListBriefEventsOutResult) SetEvents(value []BriefEventDescription) { s.Events = value }

type BriefEventDescription struct {
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
}

func (s *BriefEventDescription) GetName() string              { return s.Name }
func (s *BriefEventDescription) SetName(value string)         { s.Name = value }
func (s *BriefEventDescription) GetDescription() *string      { return s.Description }
func (s *BriefEventDescription) SetDescription(value *string) { s.Description = value }

type GetServiceBriefIn struct {
	Token       string `json:"token"`
	ServiceName string `json:"serviceName"`
}

func (s *GetServiceBriefIn) GetToken() string            { return s.Token }
func (s *GetServiceBriefIn) SetToken(value string)       { s.Token = value }
func (s *GetServiceBriefIn) GetServiceName() string      { return s.ServiceName }
func (s *GetServiceBriefIn) SetServiceName(value string) { s.ServiceName = value }

type GetServiceBriefOut struct {
	Result *GetServiceBriefOutResult `json:"result,omitempty"`
	Error  *Error                    `json:"error,omitempty"`
}

func (s *GetServiceBriefOut) GetResult() *GetServiceBriefOutResult      { return s.Result }
func (s *GetServiceBriefOut) SetResult(value *GetServiceBriefOutResult) { s.Result = value }
func (s *GetServiceBriefOut) GetError() *Error                          { return s.Error }
func (s *GetServiceBriefOut) SetError(value *Error)                     { s.Error = value }

type GetServiceBriefOutResult struct {
	RpcService *RpcDoc          `json:"rpcService,omitempty"` // rpc/service.brief
	RpcClients []RpcDoc         `json:"rpcClients"`           // rpc/clients/*.brief
	BusProduce []SchemaDoc      `json:"busProduce"`           // data-bus/produce/*.brief
	BusConsume []SchemaDoc      `json:"busConsume"`           // data-bus/produce/*.brief
	DepsIndex  map[int64]string `json:"depsIndex"`            // Indexed service names used by fields "deps"
}

func (s *GetServiceBriefOutResult) GetRpcService() *RpcDoc              { return s.RpcService }
func (s *GetServiceBriefOutResult) SetRpcService(value *RpcDoc)         { s.RpcService = value }
func (s *GetServiceBriefOutResult) GetRpcClients() []RpcDoc             { return s.RpcClients }
func (s *GetServiceBriefOutResult) SetRpcClients(value []RpcDoc)        { s.RpcClients = value }
func (s *GetServiceBriefOutResult) GetBusProduce() []SchemaDoc          { return s.BusProduce }
func (s *GetServiceBriefOutResult) SetBusProduce(value []SchemaDoc)     { s.BusProduce = value }
func (s *GetServiceBriefOutResult) GetBusConsume() []SchemaDoc          { return s.BusConsume }
func (s *GetServiceBriefOutResult) SetBusConsume(value []SchemaDoc)     { s.BusConsume = value }
func (s *GetServiceBriefOutResult) GetDepsIndex() map[int64]string      { return s.DepsIndex }
func (s *GetServiceBriefOutResult) SetDepsIndex(value map[int64]string) { s.DepsIndex = value }

type RpcDoc struct {
	Name        string       `json:"name"`        // Service name
	Methods     []Method     `json:"methods"`     // RPC methods
	Messages    []Message    `json:"messages"`    // Message types
	ConstGroups []ConstGroup `json:"constGroups"` // Const groups
}

func (s *RpcDoc) GetName() string                   { return s.Name }
func (s *RpcDoc) SetName(value string)              { s.Name = value }
func (s *RpcDoc) GetMethods() []Method              { return s.Methods }
func (s *RpcDoc) SetMethods(value []Method)         { s.Methods = value }
func (s *RpcDoc) GetMessages() []Message            { return s.Messages }
func (s *RpcDoc) SetMessages(value []Message)       { s.Messages = value }
func (s *RpcDoc) GetConstGroups() []ConstGroup      { return s.ConstGroups }
func (s *RpcDoc) SetConstGroups(value []ConstGroup) { s.ConstGroups = value }

type Method struct {
	Idempotent  bool         `json:"idempotent"`
	Name        string       `json:"name"`
	Description string       `json:"description"`
	In          string       `json:"in"`  // Input message name
	Out         string       `json:"out"` // Output message name
	Err         *string      `json:"err,omitempty"`
	Deps        []int64      `json:"deps"` // Dependencies or dependents
	Position    Position     `json:"position"`
	Deprecated  *Deprecated  `json:"deprecated,omitempty"` // Method is deprecated if this field is not nil
	Annotations []Annotation `json:"annotations"`
}

func (s *Method) GetIdempotent() bool               { return s.Idempotent }
func (s *Method) SetIdempotent(value bool)          { s.Idempotent = value }
func (s *Method) GetName() string                   { return s.Name }
func (s *Method) SetName(value string)              { s.Name = value }
func (s *Method) GetDescription() string            { return s.Description }
func (s *Method) SetDescription(value string)       { s.Description = value }
func (s *Method) GetIn() string                     { return s.In }
func (s *Method) SetIn(value string)                { s.In = value }
func (s *Method) GetOut() string                    { return s.Out }
func (s *Method) SetOut(value string)               { s.Out = value }
func (s *Method) GetErr() *string                   { return s.Err }
func (s *Method) SetErr(value *string)              { s.Err = value }
func (s *Method) GetDeps() []int64                  { return s.Deps }
func (s *Method) SetDeps(value []int64)             { s.Deps = value }
func (s *Method) GetPosition() Position             { return s.Position }
func (s *Method) SetPosition(value Position)        { s.Position = value }
func (s *Method) GetDeprecated() *Deprecated        { return s.Deprecated }
func (s *Method) SetDeprecated(value *Deprecated)   { s.Deprecated = value }
func (s *Method) GetAnnotations() []Annotation      { return s.Annotations }
func (s *Method) SetAnnotations(value []Annotation) { s.Annotations = value }

type Position struct {
	Line int64  `json:"line"`
	File string `json:"file"`
}

func (s *Position) GetLine() int64       { return s.Line }
func (s *Position) SetLine(value int64)  { s.Line = value }
func (s *Position) GetFile() string      { return s.File }
func (s *Position) SetFile(value string) { s.File = value }

type Deprecated struct {
	Since string `json:"since"` // Date when deprecation was added, format YYYY-MM-DD
}

func (s *Deprecated) GetSince() string      { return s.Since }
func (s *Deprecated) SetSince(value string) { s.Since = value }

type Annotation struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

func (s *Annotation) GetName() string       { return s.Name }
func (s *Annotation) SetName(value string)  { s.Name = value }
func (s *Annotation) GetValue() string      { return s.Value }
func (s *Annotation) SetValue(value string) { s.Value = value }

type Message struct {
	Name        string       `json:"name"`   // Message name defined in document
	Fields      []Field      `json:"fields"` // Message fields
	Position    Position     `json:"position"`
	Annotations []Annotation `json:"annotations"`
}

func (s *Message) GetName() string                   { return s.Name }
func (s *Message) SetName(value string)              { s.Name = value }
func (s *Message) GetFields() []Field                { return s.Fields }
func (s *Message) SetFields(value []Field)           { s.Fields = value }
func (s *Message) GetPosition() Position             { return s.Position }
func (s *Message) SetPosition(value Position)        { s.Position = value }
func (s *Message) GetAnnotations() []Annotation      { return s.Annotations }
func (s *Message) SetAnnotations(value []Annotation) { s.Annotations = value }

type Field struct {
	Name        string       `json:"name"`                 // Field name
	Description string       `json:"description"`          // Description
	Type        string       `json:"type"`                 // String representation of type
	Message     *string      `json:"message,omitempty"`    // Name of message used for type
	ConstGroup  *string      `json:"constGroup,omitempty"` // Name of const group used for type
	Deps        []int64      `json:"deps"`                 // Dependencies of dependents
	Position    Position     `json:"position"`
	Deprecated  *Deprecated  `json:"deprecated,omitempty"` // Field is deprecated if this field is not nil
	Annotations []Annotation `json:"annotations"`
}

func (s *Field) GetName() string                   { return s.Name }
func (s *Field) SetName(value string)              { s.Name = value }
func (s *Field) GetDescription() string            { return s.Description }
func (s *Field) SetDescription(value string)       { s.Description = value }
func (s *Field) GetType() string                   { return s.Type }
func (s *Field) SetType(value string)              { s.Type = value }
func (s *Field) GetMessage() *string               { return s.Message }
func (s *Field) SetMessage(value *string)          { s.Message = value }
func (s *Field) GetConstGroup() *string            { return s.ConstGroup }
func (s *Field) SetConstGroup(value *string)       { s.ConstGroup = value }
func (s *Field) GetDeps() []int64                  { return s.Deps }
func (s *Field) SetDeps(value []int64)             { s.Deps = value }
func (s *Field) GetPosition() Position             { return s.Position }
func (s *Field) SetPosition(value Position)        { s.Position = value }
func (s *Field) GetDeprecated() *Deprecated        { return s.Deprecated }
func (s *Field) SetDeprecated(value *Deprecated)   { s.Deprecated = value }
func (s *Field) GetAnnotations() []Annotation      { return s.Annotations }
func (s *Field) SetAnnotations(value []Annotation) { s.Annotations = value }

type ConstGroup struct {
	Name        string       `json:"name"` // Const group name
	Type        string       `json:"type"` // Values type: string or int
	Typed       bool         `json:"typed"`
	Values      []ConstValue `json:"values"` // Const group values
	Deps        []int64      `json:"deps"`   // Dependencies or dependents
	Position    Position     `json:"position"`
	Annotations []Annotation `json:"annotations"`
}

func (s *ConstGroup) GetName() string                   { return s.Name }
func (s *ConstGroup) SetName(value string)              { s.Name = value }
func (s *ConstGroup) GetType() string                   { return s.Type }
func (s *ConstGroup) SetType(value string)              { s.Type = value }
func (s *ConstGroup) GetTyped() bool                    { return s.Typed }
func (s *ConstGroup) SetTyped(value bool)               { s.Typed = value }
func (s *ConstGroup) GetValues() []ConstValue           { return s.Values }
func (s *ConstGroup) SetValues(value []ConstValue)      { s.Values = value }
func (s *ConstGroup) GetDeps() []int64                  { return s.Deps }
func (s *ConstGroup) SetDeps(value []int64)             { s.Deps = value }
func (s *ConstGroup) GetPosition() Position             { return s.Position }
func (s *ConstGroup) SetPosition(value Position)        { s.Position = value }
func (s *ConstGroup) GetAnnotations() []Annotation      { return s.Annotations }
func (s *ConstGroup) SetAnnotations(value []Annotation) { s.Annotations = value }

type ConstValue struct {
	Name        string       `json:"name"`        // Const value name
	Description string       `json:"description"` // Description
	IntValue    *int64       `json:"intValue,omitempty"`
	StringValue *string      `json:"stringValue,omitempty"`
	Deps        []int64      `json:"deps"`                 // Dependencies or dependents
	Deprecated  *Deprecated  `json:"deprecated,omitempty"` // ConstValue is deprecated if this field is not nil
	Position    Position     `json:"position"`
	Annotations []Annotation `json:"annotations"`
}

func (s *ConstValue) GetName() string                   { return s.Name }
func (s *ConstValue) SetName(value string)              { s.Name = value }
func (s *ConstValue) GetDescription() string            { return s.Description }
func (s *ConstValue) SetDescription(value string)       { s.Description = value }
func (s *ConstValue) GetIntValue() *int64               { return s.IntValue }
func (s *ConstValue) SetIntValue(value *int64)          { s.IntValue = value }
func (s *ConstValue) GetStringValue() *string           { return s.StringValue }
func (s *ConstValue) SetStringValue(value *string)      { s.StringValue = value }
func (s *ConstValue) GetDeps() []int64                  { return s.Deps }
func (s *ConstValue) SetDeps(value []int64)             { s.Deps = value }
func (s *ConstValue) GetDeprecated() *Deprecated        { return s.Deprecated }
func (s *ConstValue) SetDeprecated(value *Deprecated)   { s.Deprecated = value }
func (s *ConstValue) GetPosition() Position             { return s.Position }
func (s *ConstValue) SetPosition(value Position)        { s.Position = value }
func (s *ConstValue) GetAnnotations() []Annotation      { return s.Annotations }
func (s *ConstValue) SetAnnotations(value []Annotation) { s.Annotations = value }

type SchemaDoc struct {
	Name         string       `json:"name"`                 // Schema name
	Description  string       `json:"description"`          // Description
	Message      string       `json:"message"`              // Root message type name
	Messages     []Message    `json:"messages"`             // Messages types
	ConstGroups  []ConstGroup `json:"constGroups"`          // Const groups
	Deps         []int64      `json:"deps"`                 // Dependencies or dependents
	OwnerName    string       `json:"ownerName"`            // Schema owner name
	OwnerConsume bool         `json:"ownerConsume"`         // Role of schema owner, true if consume
	Deprecated   *Deprecated  `json:"deprecated,omitempty"` // Schema is deprecated if this field is not nil
	Annotations  []Annotation `json:"annotations"`
}

func (s *SchemaDoc) GetName() string                   { return s.Name }
func (s *SchemaDoc) SetName(value string)              { s.Name = value }
func (s *SchemaDoc) GetDescription() string            { return s.Description }
func (s *SchemaDoc) SetDescription(value string)       { s.Description = value }
func (s *SchemaDoc) GetMessage() string                { return s.Message }
func (s *SchemaDoc) SetMessage(value string)           { s.Message = value }
func (s *SchemaDoc) GetMessages() []Message            { return s.Messages }
func (s *SchemaDoc) SetMessages(value []Message)       { s.Messages = value }
func (s *SchemaDoc) GetConstGroups() []ConstGroup      { return s.ConstGroups }
func (s *SchemaDoc) SetConstGroups(value []ConstGroup) { s.ConstGroups = value }
func (s *SchemaDoc) GetDeps() []int64                  { return s.Deps }
func (s *SchemaDoc) SetDeps(value []int64)             { s.Deps = value }
func (s *SchemaDoc) GetOwnerName() string              { return s.OwnerName }
func (s *SchemaDoc) SetOwnerName(value string)         { s.OwnerName = value }
func (s *SchemaDoc) GetOwnerConsume() bool             { return s.OwnerConsume }
func (s *SchemaDoc) SetOwnerConsume(value bool)        { s.OwnerConsume = value }
func (s *SchemaDoc) GetDeprecated() *Deprecated        { return s.Deprecated }
func (s *SchemaDoc) SetDeprecated(value *Deprecated)   { s.Deprecated = value }
func (s *SchemaDoc) GetAnnotations() []Annotation      { return s.Annotations }
func (s *SchemaDoc) SetAnnotations(value []Annotation) { s.Annotations = value }

type Error struct {
	Message string        `json:"message"`
	Details *ErrorDetails `json:"details,omitempty"` // опциональная детализация ошибки
}

func (s *Error) GetMessage() string             { return s.Message }
func (s *Error) SetMessage(value string)        { s.Message = value }
func (s *Error) GetDetails() *ErrorDetails      { return s.Details }
func (s *Error) SetDetails(value *ErrorDetails) { s.Details = value }

type ErrorDetails struct {
	Unauthorized *bool            `json:"unauthorized,omitempty"` // пользователь не авторизован
	Forbidden    *bool            `json:"forbidden,omitempty"`    // у пользователя/бота нет прав на выполнение операции
	NotFound     *bool            `json:"notFound,omitempty"`     // информация по запрашиваемым параметрам не найдена
	Specific     *SpecificDetails `json:"specific,omitempty"`
}

func (s *ErrorDetails) GetUnauthorized() *bool             { return s.Unauthorized }
func (s *ErrorDetails) SetUnauthorized(value *bool)        { s.Unauthorized = value }
func (s *ErrorDetails) GetForbidden() *bool                { return s.Forbidden }
func (s *ErrorDetails) SetForbidden(value *bool)           { s.Forbidden = value }
func (s *ErrorDetails) GetNotFound() *bool                 { return s.NotFound }
func (s *ErrorDetails) SetNotFound(value *bool)            { s.NotFound = value }
func (s *ErrorDetails) GetSpecific() *SpecificDetails      { return s.Specific }
func (s *ErrorDetails) SetSpecific(value *SpecificDetails) { s.Specific = value }

type SpecificDetails struct {
	CreateAutoCanary         *SpecificDetailsCreateAutoCanary `json:"createAutoCanary,omitempty"`         // детализации ошибки, связанной с созданием автоканарейки
	ValidateAutoCanaryConfig *[]string                        `json:"validateAutoCanaryConfig,omitempty"` // детализация ошибки, связанной валидацией конфигурации автоканарейки
}

func (s *SpecificDetails) GetCreateAutoCanary() *SpecificDetailsCreateAutoCanary {
	return s.CreateAutoCanary
}
func (s *SpecificDetails) SetCreateAutoCanary(value *SpecificDetailsCreateAutoCanary) {
	s.CreateAutoCanary = value
}
func (s *SpecificDetails) GetValidateAutoCanaryConfig() *[]string { return s.ValidateAutoCanaryConfig }
func (s *SpecificDetails) SetValidateAutoCanaryConfig(value *[]string) {
	s.ValidateAutoCanaryConfig = value
}

type SpecificDetailsCreateAutoCanary struct {
	InvalidInput        *bool     `json:"invalidInput,omitempty"`        // ошибка во входных параметрах
	MissedCanaryOptions *bool     `json:"missedCanaryOptions,omitempty"` // не заданы опции канарейки
	AlreadyExists       *bool     `json:"alreadyExists,omitempty"`       // автоканарейка уже создана
	ConfigNotFound      *bool     `json:"configNotFound,omitempty"`      // конфигурация автоканареки не найдена
	ValidationErrors    *[]string `json:"validationErrors,omitempty"`    // ошибки валидации конфигурации
}

func (s *SpecificDetailsCreateAutoCanary) GetInvalidInput() *bool      { return s.InvalidInput }
func (s *SpecificDetailsCreateAutoCanary) SetInvalidInput(value *bool) { s.InvalidInput = value }
func (s *SpecificDetailsCreateAutoCanary) GetMissedCanaryOptions() *bool {
	return s.MissedCanaryOptions
}
func (s *SpecificDetailsCreateAutoCanary) SetMissedCanaryOptions(value *bool) {
	s.MissedCanaryOptions = value
}
func (s *SpecificDetailsCreateAutoCanary) GetAlreadyExists() *bool        { return s.AlreadyExists }
func (s *SpecificDetailsCreateAutoCanary) SetAlreadyExists(value *bool)   { s.AlreadyExists = value }
func (s *SpecificDetailsCreateAutoCanary) GetConfigNotFound() *bool       { return s.ConfigNotFound }
func (s *SpecificDetailsCreateAutoCanary) SetConfigNotFound(value *bool)  { s.ConfigNotFound = value }
func (s *SpecificDetailsCreateAutoCanary) GetValidationErrors() *[]string { return s.ValidationErrors }
func (s *SpecificDetailsCreateAutoCanary) SetValidationErrors(value *[]string) {
	s.ValidationErrors = value
}

type ListServicesIn struct {
	ServiceNames *[]string `json:"serviceNames,omitempty"`
	Owners       *[]string `json:"owners,omitempty"`
	Units        *[]string `json:"units,omitempty"`
	Tags         *[]string `json:"tags,omitempty"`
	Deleted      *bool     `json:"deleted,omitempty"`
	Token        string    `json:"token"`
}

func (s *ListServicesIn) GetServiceNames() *[]string      { return s.ServiceNames }
func (s *ListServicesIn) SetServiceNames(value *[]string) { s.ServiceNames = value }
func (s *ListServicesIn) GetOwners() *[]string            { return s.Owners }
func (s *ListServicesIn) SetOwners(value *[]string)       { s.Owners = value }
func (s *ListServicesIn) GetUnits() *[]string             { return s.Units }
func (s *ListServicesIn) SetUnits(value *[]string)        { s.Units = value }
func (s *ListServicesIn) GetTags() *[]string              { return s.Tags }
func (s *ListServicesIn) SetTags(value *[]string)         { s.Tags = value }
func (s *ListServicesIn) GetDeleted() *bool               { return s.Deleted }
func (s *ListServicesIn) SetDeleted(value *bool)          { s.Deleted = value }
func (s *ListServicesIn) GetToken() string                { return s.Token }
func (s *ListServicesIn) SetToken(value string)           { s.Token = value }

type ListServicesOut struct {
	Result *[]ListServicesOutResult `json:"result,omitempty"`
	Error  *Error                   `json:"error,omitempty"`
}

func (s *ListServicesOut) GetResult() *[]ListServicesOutResult      { return s.Result }
func (s *ListServicesOut) SetResult(value *[]ListServicesOutResult) { s.Result = value }
func (s *ListServicesOut) GetError() *Error                         { return s.Error }
func (s *ListServicesOut) SetError(value *Error)                    { s.Error = value }

type ListServicesOutResult struct {
	Name      string  `json:"name"`           // имя сервиса
	CreatedAt string  `json:"createdAt"`      // дата создания
	Kind      *string `json:"kind,omitempty"` // тип сервиса - const ServiceKind
	// Deprecated: use criticalness instead
	Criticality  string         `json:"criticality"`           // уровень критичности - const ServiceCriticality
	Criticalness CritLevel      `json:"criticalness"`          // уровень критичности сервиса
	UserOwner    *UserOwner     `json:"userOwner,omitempty"`   // владелец сервиса (nickname пользователя)
	UnitOwner    *UnitOwner     `json:"unitOwner,omitempty"`   // юнит, к которому приписан сервис (id)
	TeamOwner    *TeamOwner     `json:"teamOwner,omitempty"`   // команда, к которой приписан сервис
	Engine       *ServiceEngine `json:"engine,omitempty"`      // информация о движке исполнения сервиса
	Description  *string        `json:"description,omitempty"` // описание сервиса
	OnPaas       bool           `json:"onPaas"`                // сервис на PaaS
	OnJibe       bool           `json:"onJibe"`                // сервис на Jibe
	OnNavigator  bool           `json:"onNavigator"`           // сервис использует Navigator
	// Deprecated: no services without mTLS
	MtlsEnabled        bool                               `json:"mtlsEnabled"`      // сервис использует mTLS
	AuthEnabled        bool                               `json:"authEnabled"`      // включена межсервисная авторизация
	MonitoringStatus   string                             `json:"monitoringStatus"` // статус передачи сервиса в мониторинг 24/7 - const ServiceMonitoringStatus
	TestCoverage       float64                            `json:"testCoverage"`
	RepositoryUrl      *string                            `json:"repositoryUrl,omitempty"`
	RepositoryCloneUrl *string                            `json:"repositoryCloneUrl,omitempty"`
	Environments       map[string]ServiceEnvironmentShort `json:"environments"`
	Tags               []string                           `json:"tags"`
	SupportSlackChanel *SlackSupportChannel               `json:"supportSlackChanel,omitempty"` // канал поддержки
	SecurityScore      *ServiceSecurityScore              `json:"securityScore,omitempty"`      // общие метрики безопасности сервиса
}

func (s *ListServicesOutResult) GetName() string           { return s.Name }
func (s *ListServicesOutResult) SetName(value string)      { s.Name = value }
func (s *ListServicesOutResult) GetCreatedAt() string      { return s.CreatedAt }
func (s *ListServicesOutResult) SetCreatedAt(value string) { s.CreatedAt = value }
func (s *ListServicesOutResult) GetKind() *string          { return s.Kind }
func (s *ListServicesOutResult) SetKind(value *string)     { s.Kind = value }

// Deprecated: use criticalness instead
func (s *ListServicesOutResult) GetCriticality() string { return s.Criticality }

// Deprecated: use criticalness instead
func (s *ListServicesOutResult) SetCriticality(value string)     { s.Criticality = value }
func (s *ListServicesOutResult) GetCriticalness() CritLevel      { return s.Criticalness }
func (s *ListServicesOutResult) SetCriticalness(value CritLevel) { s.Criticalness = value }
func (s *ListServicesOutResult) GetUserOwner() *UserOwner        { return s.UserOwner }
func (s *ListServicesOutResult) SetUserOwner(value *UserOwner)   { s.UserOwner = value }
func (s *ListServicesOutResult) GetUnitOwner() *UnitOwner        { return s.UnitOwner }
func (s *ListServicesOutResult) SetUnitOwner(value *UnitOwner)   { s.UnitOwner = value }
func (s *ListServicesOutResult) GetTeamOwner() *TeamOwner        { return s.TeamOwner }
func (s *ListServicesOutResult) SetTeamOwner(value *TeamOwner)   { s.TeamOwner = value }
func (s *ListServicesOutResult) GetEngine() *ServiceEngine       { return s.Engine }
func (s *ListServicesOutResult) SetEngine(value *ServiceEngine)  { s.Engine = value }
func (s *ListServicesOutResult) GetDescription() *string         { return s.Description }
func (s *ListServicesOutResult) SetDescription(value *string)    { s.Description = value }
func (s *ListServicesOutResult) GetOnPaas() bool                 { return s.OnPaas }
func (s *ListServicesOutResult) SetOnPaas(value bool)            { s.OnPaas = value }
func (s *ListServicesOutResult) GetOnJibe() bool                 { return s.OnJibe }
func (s *ListServicesOutResult) SetOnJibe(value bool)            { s.OnJibe = value }
func (s *ListServicesOutResult) GetOnNavigator() bool            { return s.OnNavigator }
func (s *ListServicesOutResult) SetOnNavigator(value bool)       { s.OnNavigator = value }

// Deprecated: no services without mTLS
func (s *ListServicesOutResult) GetMtlsEnabled() bool { return s.MtlsEnabled }

// Deprecated: no services without mTLS
func (s *ListServicesOutResult) SetMtlsEnabled(value bool)           { s.MtlsEnabled = value }
func (s *ListServicesOutResult) GetAuthEnabled() bool                { return s.AuthEnabled }
func (s *ListServicesOutResult) SetAuthEnabled(value bool)           { s.AuthEnabled = value }
func (s *ListServicesOutResult) GetMonitoringStatus() string         { return s.MonitoringStatus }
func (s *ListServicesOutResult) SetMonitoringStatus(value string)    { s.MonitoringStatus = value }
func (s *ListServicesOutResult) GetTestCoverage() float64            { return s.TestCoverage }
func (s *ListServicesOutResult) SetTestCoverage(value float64)       { s.TestCoverage = value }
func (s *ListServicesOutResult) GetRepositoryUrl() *string           { return s.RepositoryUrl }
func (s *ListServicesOutResult) SetRepositoryUrl(value *string)      { s.RepositoryUrl = value }
func (s *ListServicesOutResult) GetRepositoryCloneUrl() *string      { return s.RepositoryCloneUrl }
func (s *ListServicesOutResult) SetRepositoryCloneUrl(value *string) { s.RepositoryCloneUrl = value }
func (s *ListServicesOutResult) GetEnvironments() map[string]ServiceEnvironmentShort {
	return s.Environments
}
func (s *ListServicesOutResult) SetEnvironments(value map[string]ServiceEnvironmentShort) {
	s.Environments = value
}
func (s *ListServicesOutResult) GetTags() []string      { return s.Tags }
func (s *ListServicesOutResult) SetTags(value []string) { s.Tags = value }
func (s *ListServicesOutResult) GetSupportSlackChanel() *SlackSupportChannel {
	return s.SupportSlackChanel
}
func (s *ListServicesOutResult) SetSupportSlackChanel(value *SlackSupportChannel) {
	s.SupportSlackChanel = value
}
func (s *ListServicesOutResult) GetSecurityScore() *ServiceSecurityScore { return s.SecurityScore }
func (s *ListServicesOutResult) SetSecurityScore(value *ServiceSecurityScore) {
	s.SecurityScore = value
}

type UserOwner struct {
	Id      int64  `json:"id"`
	Deleted bool   `json:"deleted"`
	Login   string `json:"login"`
}

func (s *UserOwner) GetId() int64          { return s.Id }
func (s *UserOwner) SetId(value int64)     { s.Id = value }
func (s *UserOwner) GetDeleted() bool      { return s.Deleted }
func (s *UserOwner) SetDeleted(value bool) { s.Deleted = value }
func (s *UserOwner) GetLogin() string      { return s.Login }
func (s *UserOwner) SetLogin(value string) { s.Login = value }

type UnitOwner struct {
	// Deprecated: see comment
	Id      string `json:"id"` // use slug field
	Name    string `json:"name"`
	IdInt   *int64 `json:"idInt,omitempty"` // Temporary field, will be renamed to id after removing deprecated
	Deleted bool   `json:"deleted"`
	Slug    string `json:"slug"`
}

// Deprecated: see comment
func (s *UnitOwner) GetId() string { return s.Id }

// Deprecated: see comment
func (s *UnitOwner) SetId(value string)    { s.Id = value }
func (s *UnitOwner) GetName() string       { return s.Name }
func (s *UnitOwner) SetName(value string)  { s.Name = value }
func (s *UnitOwner) GetIdInt() *int64      { return s.IdInt }
func (s *UnitOwner) SetIdInt(value *int64) { s.IdInt = value }
func (s *UnitOwner) GetDeleted() bool      { return s.Deleted }
func (s *UnitOwner) SetDeleted(value bool) { s.Deleted = value }
func (s *UnitOwner) GetSlug() string       { return s.Slug }
func (s *UnitOwner) SetSlug(value string)  { s.Slug = value }

type TeamOwner struct {
	Id      int64  `json:"id"`
	ExtId   string `json:"extId"`
	Deleted bool   `json:"deleted"`
	Name    string `json:"name"`
}

func (s *TeamOwner) GetId() int64          { return s.Id }
func (s *TeamOwner) SetId(value int64)     { s.Id = value }
func (s *TeamOwner) GetExtId() string      { return s.ExtId }
func (s *TeamOwner) SetExtId(value string) { s.ExtId = value }
func (s *TeamOwner) GetDeleted() bool      { return s.Deleted }
func (s *TeamOwner) SetDeleted(value bool) { s.Deleted = value }
func (s *TeamOwner) GetName() string       { return s.Name }
func (s *TeamOwner) SetName(value string)  { s.Name = value }

type ServiceEngine struct {
	Name    string  `json:"name"`
	Version *string `json:"version,omitempty"`
}

func (s *ServiceEngine) GetName() string          { return s.Name }
func (s *ServiceEngine) SetName(value string)     { s.Name = value }
func (s *ServiceEngine) GetVersion() *string      { return s.Version }
func (s *ServiceEngine) SetVersion(value *string) { s.Version = value }

type ServiceEnvironmentShort struct {
	ClustersToDeploy []string     `json:"clustersToDeploy"`
	Mesh             *ServiceMesh `json:"mesh,omitempty"`
	CloudReady       bool         `json:"cloudReady"`
}

func (s *ServiceEnvironmentShort) GetClustersToDeploy() []string      { return s.ClustersToDeploy }
func (s *ServiceEnvironmentShort) SetClustersToDeploy(value []string) { s.ClustersToDeploy = value }
func (s *ServiceEnvironmentShort) GetMesh() *ServiceMesh              { return s.Mesh }
func (s *ServiceEnvironmentShort) SetMesh(value *ServiceMesh)         { s.Mesh = value }
func (s *ServiceEnvironmentShort) GetCloudReady() bool                { return s.CloudReady }
func (s *ServiceEnvironmentShort) SetCloudReady(value bool)           { s.CloudReady = value }

type ServiceMesh struct {
	Type string `json:"type"` // тип mesh: navigator или istio
}

func (s *ServiceMesh) GetType() string      { return s.Type }
func (s *ServiceMesh) SetType(value string) { s.Type = value }

type SlackSupportChannel struct {
	Id        string `json:"id"`
	Name      string `json:"name"`
	Inherited bool   `json:"inherited"` // унаследован от канала поддержки юнита
}

func (s *SlackSupportChannel) GetId() string           { return s.Id }
func (s *SlackSupportChannel) SetId(value string)      { s.Id = value }
func (s *SlackSupportChannel) GetName() string         { return s.Name }
func (s *SlackSupportChannel) SetName(value string)    { s.Name = value }
func (s *SlackSupportChannel) GetInherited() bool      { return s.Inherited }
func (s *SlackSupportChannel) SetInherited(value bool) { s.Inherited = value }

type ServiceSecurityScore struct {
	Score                  float64              `json:"score"`
	TrafficLight           string               `json:"trafficLight"`
	Penalties              []PenaltyDescription `json:"penalties"`
	Criticality            *string              `json:"criticality,omitempty"`            // security критичность сервиса 'low'| 'medium'|'high'
	CriticalityDescription *[]string            `json:"criticalityDescription,omitempty"` // описание для критичности, в случае, если она выше low
}

func (s *ServiceSecurityScore) GetScore() float64                       { return s.Score }
func (s *ServiceSecurityScore) SetScore(value float64)                  { s.Score = value }
func (s *ServiceSecurityScore) GetTrafficLight() string                 { return s.TrafficLight }
func (s *ServiceSecurityScore) SetTrafficLight(value string)            { s.TrafficLight = value }
func (s *ServiceSecurityScore) GetPenalties() []PenaltyDescription      { return s.Penalties }
func (s *ServiceSecurityScore) SetPenalties(value []PenaltyDescription) { s.Penalties = value }
func (s *ServiceSecurityScore) GetCriticality() *string                 { return s.Criticality }
func (s *ServiceSecurityScore) SetCriticality(value *string)            { s.Criticality = value }
func (s *ServiceSecurityScore) GetCriticalityDescription() *[]string    { return s.CriticalityDescription }
func (s *ServiceSecurityScore) SetCriticalityDescription(value *[]string) {
	s.CriticalityDescription = value
}

type PenaltyDescription struct {
	Penalty     float64 `json:"penalty"`
	Description string  `json:"description"`
}

func (s *PenaltyDescription) GetPenalty() float64         { return s.Penalty }
func (s *PenaltyDescription) SetPenalty(value float64)    { s.Penalty = value }
func (s *PenaltyDescription) GetDescription() string      { return s.Description }
func (s *PenaltyDescription) SetDescription(value string) { s.Description = value }

type GetBriefEventIn struct {
	Token     string `json:"token"`
	EventName string `json:"eventName"`
}

func (s *GetBriefEventIn) GetToken() string          { return s.Token }
func (s *GetBriefEventIn) SetToken(value string)     { s.Token = value }
func (s *GetBriefEventIn) GetEventName() string      { return s.EventName }
func (s *GetBriefEventIn) SetEventName(value string) { s.EventName = value }

type GetBriefEventOut struct {
	Result *GetBriefEventOutResult `json:"result,omitempty"`
	Error  *Error                  `json:"error,omitempty"`
}

func (s *GetBriefEventOut) GetResult() *GetBriefEventOutResult      { return s.Result }
func (s *GetBriefEventOut) SetResult(value *GetBriefEventOutResult) { s.Result = value }
func (s *GetBriefEventOut) GetError() *Error                        { return s.Error }
func (s *GetBriefEventOut) SetError(value *Error)                   { s.Error = value }

type GetBriefEventOutResult struct {
	Owner     *GetBriefSchemaInfo  `json:"owner,omitempty"`
	Producers []GetBriefSchemaInfo `json:"producers"`
	Consumers []GetBriefSchemaInfo `json:"consumers"`
	Source    []byte               `json:"source"` // Raw content
}

func (s *GetBriefEventOutResult) GetOwner() *GetBriefSchemaInfo           { return s.Owner }
func (s *GetBriefEventOutResult) SetOwner(value *GetBriefSchemaInfo)      { s.Owner = value }
func (s *GetBriefEventOutResult) GetProducers() []GetBriefSchemaInfo      { return s.Producers }
func (s *GetBriefEventOutResult) SetProducers(value []GetBriefSchemaInfo) { s.Producers = value }
func (s *GetBriefEventOutResult) GetConsumers() []GetBriefSchemaInfo      { return s.Consumers }
func (s *GetBriefEventOutResult) SetConsumers(value []GetBriefSchemaInfo) { s.Consumers = value }
func (s *GetBriefEventOutResult) GetSource() []byte                       { return s.Source }
func (s *GetBriefEventOutResult) SetSource(value []byte)                  { s.Source = value }

type GetBriefSchemaInfo struct {
	ServiceName string `json:"serviceName"`
	Owner       bool   `json:"owner"`
	Consume     bool   `json:"consume"`
}

func (s *GetBriefSchemaInfo) GetServiceName() string      { return s.ServiceName }
func (s *GetBriefSchemaInfo) SetServiceName(value string) { s.ServiceName = value }
func (s *GetBriefSchemaInfo) GetOwner() bool              { return s.Owner }
func (s *GetBriefSchemaInfo) SetOwner(value bool)         { s.Owner = value }
func (s *GetBriefSchemaInfo) GetConsume() bool            { return s.Consume }
func (s *GetBriefSchemaInfo) SetConsume(value bool)       { s.Consume = value }
