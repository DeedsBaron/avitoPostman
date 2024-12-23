// Code generated - DO NOT EDIT.
package paas_api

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
