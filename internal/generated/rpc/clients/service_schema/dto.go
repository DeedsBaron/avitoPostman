// Code generated - DO NOT EDIT.
package service_schema

type ServiceName struct {
	ServiceName string `json:"serviceName"`
}

func (s *ServiceName) GetServiceName() string      { return s.ServiceName }
func (s *ServiceName) SetServiceName(value string) { s.ServiceName = value }

type DocsOut struct {
	Docs  *Docs   `json:"docs,omitempty"`
	Error *string `json:"error,omitempty"` // Explanation in case of document problems
}

func (s *DocsOut) GetDocs() *Docs         { return s.Docs }
func (s *DocsOut) SetDocs(value *Docs)    { s.Docs = value }
func (s *DocsOut) GetError() *string      { return s.Error }
func (s *DocsOut) SetError(value *string) { s.Error = value }

type Docs struct {
	RpcService    *RpcDoc          `json:"rpcService,omitempty"` // rpc/service.brief
	RpcClients    []RpcDoc         `json:"rpcClients"`           // rpc/clients/*.brief
	BusProduce    []SchemaDoc      `json:"busProduce"`           // data-bus/produce/*.brief
	BusConsume    []SchemaDoc      `json:"busConsume"`           // data-bus/consume/*.brief
	QaasQueues    []SchemaDoc      `json:"qaasQueues"`           // qaas/*.brief
	MfeExposes    *MfeDoc          `json:"mfeExposes,omitempty"` // microfrontend/exposes.brief
	MfeRemotes    []MfeDoc         `json:"mfeRemotes"`           // microfrontend/remotes/*.brief
	MfeBusProduce []SchemaDoc      `json:"mfeBusProduce"`        // microfrontend/eventbus/produce/*.brief
	MfeBusConsume []SchemaDoc      `json:"mfeBusConsume"`        // microfrontend/eventbus/consume/*.brief
	DepsIndex     map[int64]string `json:"depsIndex"`            // Indexed service names used by fields "deps"
	FilesIndex    map[int64]string `json:"filesIndex"`           // Indexed file names used by fields "file"
}

func (s *Docs) GetRpcService() *RpcDoc               { return s.RpcService }
func (s *Docs) SetRpcService(value *RpcDoc)          { s.RpcService = value }
func (s *Docs) GetRpcClients() []RpcDoc              { return s.RpcClients }
func (s *Docs) SetRpcClients(value []RpcDoc)         { s.RpcClients = value }
func (s *Docs) GetBusProduce() []SchemaDoc           { return s.BusProduce }
func (s *Docs) SetBusProduce(value []SchemaDoc)      { s.BusProduce = value }
func (s *Docs) GetBusConsume() []SchemaDoc           { return s.BusConsume }
func (s *Docs) SetBusConsume(value []SchemaDoc)      { s.BusConsume = value }
func (s *Docs) GetQaasQueues() []SchemaDoc           { return s.QaasQueues }
func (s *Docs) SetQaasQueues(value []SchemaDoc)      { s.QaasQueues = value }
func (s *Docs) GetMfeExposes() *MfeDoc               { return s.MfeExposes }
func (s *Docs) SetMfeExposes(value *MfeDoc)          { s.MfeExposes = value }
func (s *Docs) GetMfeRemotes() []MfeDoc              { return s.MfeRemotes }
func (s *Docs) SetMfeRemotes(value []MfeDoc)         { s.MfeRemotes = value }
func (s *Docs) GetMfeBusProduce() []SchemaDoc        { return s.MfeBusProduce }
func (s *Docs) SetMfeBusProduce(value []SchemaDoc)   { s.MfeBusProduce = value }
func (s *Docs) GetMfeBusConsume() []SchemaDoc        { return s.MfeBusConsume }
func (s *Docs) SetMfeBusConsume(value []SchemaDoc)   { s.MfeBusConsume = value }
func (s *Docs) GetDepsIndex() map[int64]string       { return s.DepsIndex }
func (s *Docs) SetDepsIndex(value map[int64]string)  { s.DepsIndex = value }
func (s *Docs) GetFilesIndex() map[int64]string      { return s.FilesIndex }
func (s *Docs) SetFilesIndex(value map[int64]string) { s.FilesIndex = value }

type RpcDoc struct {
	Name        string       `json:"name"`        // Service name
	Methods     []Method     `json:"methods"`     // RPC methods
	Messages    []Message    `json:"messages"`    // Message types
	ConstGroups []ConstGroup `json:"constGroups"` // Const groups
	Deps        []int64      `json:"deps"`        // Dependencies or dependents
	Source      string       `json:"source"`      // Document source code
}

func (s *RpcDoc) GetName() string                   { return s.Name }
func (s *RpcDoc) SetName(value string)              { s.Name = value }
func (s *RpcDoc) GetMethods() []Method              { return s.Methods }
func (s *RpcDoc) SetMethods(value []Method)         { s.Methods = value }
func (s *RpcDoc) GetMessages() []Message            { return s.Messages }
func (s *RpcDoc) SetMessages(value []Message)       { s.Messages = value }
func (s *RpcDoc) GetConstGroups() []ConstGroup      { return s.ConstGroups }
func (s *RpcDoc) SetConstGroups(value []ConstGroup) { s.ConstGroups = value }
func (s *RpcDoc) GetDeps() []int64                  { return s.Deps }
func (s *RpcDoc) SetDeps(value []int64)             { s.Deps = value }
func (s *RpcDoc) GetSource() string                 { return s.Source }
func (s *RpcDoc) SetSource(value string)            { s.Source = value }

type Method struct {
	Idempotent  bool         `json:"idempotent"`
	Name        string       `json:"name"`
	Description string       `json:"description"`
	In          string       `json:"in"`  // Input message name
	Out         string       `json:"out"` // Output message name
	Err         *string      `json:"err,omitempty"`
	Deps        []int64      `json:"deps"`                 // Dependencies or dependents
	Deprecated  *Deprecated  `json:"deprecated,omitempty"` // Method is deprecated if this field is not nil
	Position    Position     `json:"position"`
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
func (s *Method) GetDeprecated() *Deprecated        { return s.Deprecated }
func (s *Method) SetDeprecated(value *Deprecated)   { s.Deprecated = value }
func (s *Method) GetPosition() Position             { return s.Position }
func (s *Method) SetPosition(value Position)        { s.Position = value }
func (s *Method) GetAnnotations() []Annotation      { return s.Annotations }
func (s *Method) SetAnnotations(value []Annotation) { s.Annotations = value }

type Deprecated struct {
	Since string `json:"since"` // Date when deprecation was added, format YYYY-MM-DD
}

func (s *Deprecated) GetSince() string      { return s.Since }
func (s *Deprecated) SetSince(value string) { s.Since = value }

type Position struct {
	Offset int64 `json:"offset"` // Character offset in source code
	Line   int64 `json:"line"`   // Line number, starts from 1
	Column int64 `json:"column"` // Character in line, starts from 1
	File   int64 `json:"file"`   // File id. See name in filesIndex
}

func (s *Position) GetOffset() int64      { return s.Offset }
func (s *Position) SetOffset(value int64) { s.Offset = value }
func (s *Position) GetLine() int64        { return s.Line }
func (s *Position) SetLine(value int64)   { s.Line = value }
func (s *Position) GetColumn() int64      { return s.Column }
func (s *Position) SetColumn(value int64) { s.Column = value }
func (s *Position) GetFile() int64        { return s.File }
func (s *Position) SetFile(value int64)   { s.File = value }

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
	Id            int64        `json:"id"`                      // Field id
	Name          string       `json:"name"`                    // Field name
	Description   string       `json:"description"`             // Description
	Type          string       `json:"type"`                    // String representation of type
	KeyConstGroup *string      `json:"keyConstGroup,omitempty"` // Name of const group used for the key of map type
	Message       *string      `json:"message,omitempty"`       // Name of message used for type
	ConstGroup    *string      `json:"constGroup,omitempty"`    // Name of const group used for the value of type
	Deps          []int64      `json:"deps"`                    // Dependencies of dependents
	Deprecated    *Deprecated  `json:"deprecated,omitempty"`    // Field is deprecated if this field is not nil
	Position      Position     `json:"position"`
	Annotations   []Annotation `json:"annotations"`
}

func (s *Field) GetId() int64                      { return s.Id }
func (s *Field) SetId(value int64)                 { s.Id = value }
func (s *Field) GetName() string                   { return s.Name }
func (s *Field) SetName(value string)              { s.Name = value }
func (s *Field) GetDescription() string            { return s.Description }
func (s *Field) SetDescription(value string)       { s.Description = value }
func (s *Field) GetType() string                   { return s.Type }
func (s *Field) SetType(value string)              { s.Type = value }
func (s *Field) GetKeyConstGroup() *string         { return s.KeyConstGroup }
func (s *Field) SetKeyConstGroup(value *string)    { s.KeyConstGroup = value }
func (s *Field) GetMessage() *string               { return s.Message }
func (s *Field) SetMessage(value *string)          { s.Message = value }
func (s *Field) GetConstGroup() *string            { return s.ConstGroup }
func (s *Field) SetConstGroup(value *string)       { s.ConstGroup = value }
func (s *Field) GetDeps() []int64                  { return s.Deps }
func (s *Field) SetDeps(value []int64)             { s.Deps = value }
func (s *Field) GetDeprecated() *Deprecated        { return s.Deprecated }
func (s *Field) SetDeprecated(value *Deprecated)   { s.Deprecated = value }
func (s *Field) GetPosition() Position             { return s.Position }
func (s *Field) SetPosition(value Position)        { s.Position = value }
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
	Deprecated  *Deprecated  `json:"deprecated,omitempty"` // Const value is deprecated if this field is not nil
	Deps        []int64      `json:"deps"`                 // Dependencies or dependents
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
func (s *ConstValue) GetDeprecated() *Deprecated        { return s.Deprecated }
func (s *ConstValue) SetDeprecated(value *Deprecated)   { s.Deprecated = value }
func (s *ConstValue) GetDeps() []int64                  { return s.Deps }
func (s *ConstValue) SetDeps(value []int64)             { s.Deps = value }
func (s *ConstValue) GetPosition() Position             { return s.Position }
func (s *ConstValue) SetPosition(value Position)        { s.Position = value }
func (s *ConstValue) GetAnnotations() []Annotation      { return s.Annotations }
func (s *ConstValue) SetAnnotations(value []Annotation) { s.Annotations = value }

type SchemaDoc struct {
	Name         string       `json:"name"`                 // Schema name
	Description  string       `json:"description"`          // Description
	Key          string       `json:"key"`                  // Key field name of root message
	Message      string       `json:"message"`              // Root message type name
	Messages     []Message    `json:"messages"`             // Messages types
	ConstGroups  []ConstGroup `json:"constGroups"`          // Const groups
	Deps         []int64      `json:"deps"`                 // Dependencies or dependents
	Deprecated   *Deprecated  `json:"deprecated,omitempty"` // Schema is deprecated if this field is not nil
	OwnerName    string       `json:"ownerName"`            // Name of schema owner
	OwnerConsume bool         `json:"ownerConsume"`         // Role of schema owner, true if consume
	Source       string       `json:"source"`
	Annotations  []Annotation `json:"annotations"`
}

func (s *SchemaDoc) GetName() string                   { return s.Name }
func (s *SchemaDoc) SetName(value string)              { s.Name = value }
func (s *SchemaDoc) GetDescription() string            { return s.Description }
func (s *SchemaDoc) SetDescription(value string)       { s.Description = value }
func (s *SchemaDoc) GetKey() string                    { return s.Key }
func (s *SchemaDoc) SetKey(value string)               { s.Key = value }
func (s *SchemaDoc) GetMessage() string                { return s.Message }
func (s *SchemaDoc) SetMessage(value string)           { s.Message = value }
func (s *SchemaDoc) GetMessages() []Message            { return s.Messages }
func (s *SchemaDoc) SetMessages(value []Message)       { s.Messages = value }
func (s *SchemaDoc) GetConstGroups() []ConstGroup      { return s.ConstGroups }
func (s *SchemaDoc) SetConstGroups(value []ConstGroup) { s.ConstGroups = value }
func (s *SchemaDoc) GetDeps() []int64                  { return s.Deps }
func (s *SchemaDoc) SetDeps(value []int64)             { s.Deps = value }
func (s *SchemaDoc) GetDeprecated() *Deprecated        { return s.Deprecated }
func (s *SchemaDoc) SetDeprecated(value *Deprecated)   { s.Deprecated = value }
func (s *SchemaDoc) GetOwnerName() string              { return s.OwnerName }
func (s *SchemaDoc) SetOwnerName(value string)         { s.OwnerName = value }
func (s *SchemaDoc) GetOwnerConsume() bool             { return s.OwnerConsume }
func (s *SchemaDoc) SetOwnerConsume(value bool)        { s.OwnerConsume = value }
func (s *SchemaDoc) GetSource() string                 { return s.Source }
func (s *SchemaDoc) SetSource(value string)            { s.Source = value }
func (s *SchemaDoc) GetAnnotations() []Annotation      { return s.Annotations }
func (s *SchemaDoc) SetAnnotations(value []Annotation) { s.Annotations = value }

type MfeDoc struct {
	Name       string      `json:"name"`       // Service name
	Components []Component `json:"components"` // Components
	Messages   []Message   `json:"messages"`   // Message types
	Deps       []int64     `json:"deps"`       // Dependencies or dependents
	Source     string      `json:"source"`     // Document source code
}

func (s *MfeDoc) GetName() string                 { return s.Name }
func (s *MfeDoc) SetName(value string)            { s.Name = value }
func (s *MfeDoc) GetComponents() []Component      { return s.Components }
func (s *MfeDoc) SetComponents(value []Component) { s.Components = value }
func (s *MfeDoc) GetMessages() []Message          { return s.Messages }
func (s *MfeDoc) SetMessages(value []Message)     { s.Messages = value }
func (s *MfeDoc) GetDeps() []int64                { return s.Deps }
func (s *MfeDoc) SetDeps(value []int64)           { s.Deps = value }
func (s *MfeDoc) GetSource() string               { return s.Source }
func (s *MfeDoc) SetSource(value string)          { s.Source = value }

type Component struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	In          string      `json:"in"`                   // Input message name
	Deps        []int64     `json:"deps"`                 // Dependencies or dependents
	Deprecated  *Deprecated `json:"deprecated,omitempty"` // Component is deprecated if this field is not nil
	Position    Position    `json:"position"`
}

func (s *Component) GetName() string                 { return s.Name }
func (s *Component) SetName(value string)            { s.Name = value }
func (s *Component) GetDescription() string          { return s.Description }
func (s *Component) SetDescription(value string)     { s.Description = value }
func (s *Component) GetIn() string                   { return s.In }
func (s *Component) SetIn(value string)              { s.In = value }
func (s *Component) GetDeps() []int64                { return s.Deps }
func (s *Component) SetDeps(value []int64)           { s.Deps = value }
func (s *Component) GetDeprecated() *Deprecated      { return s.Deprecated }
func (s *Component) SetDeprecated(value *Deprecated) { s.Deprecated = value }
func (s *Component) GetPosition() Position           { return s.Position }
func (s *Component) SetPosition(value Position)      { s.Position = value }
