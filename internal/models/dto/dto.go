package dto

import (
	"cURLito/internal/models"
)

type Docs struct {
	RpcService *RpcDoc `json:"rpcService,omitempty"` // rpc/service.brief
	BusProduce []SchemaDoc
	BusConsume []SchemaDoc
}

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

func (s SchemaDoc) GetMessages() []Message       { return s.Messages }
func (s SchemaDoc) GetConstGroups() []ConstGroup { return s.ConstGroups }

type RpcDoc struct {
	Name        string       `json:"name"`        // Service name
	Methods     []Method     `json:"methods"`     // RPC methods
	Messages    []Message    `json:"messages"`    // Message types
	ConstGroups []ConstGroup `json:"constGroups"` // Const groups
	Deps        []int64      `json:"deps"`        // Dependencies or dependents
	Source      string       `json:"source"`      // Document source code
}

func (r RpcDoc) GetMessages() []Message       { return r.Messages }
func (r RpcDoc) GetConstGroups() []ConstGroup { return r.ConstGroups }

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

type Deprecated struct {
	Since string `json:"since"` // Date when deprecation was added, format YYYY-MM-DD
}

type Position struct {
	Line int64  `json:"line"`
	File string `json:"file"`
}

type Annotation struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type Message struct {
	Name        string       `json:"name"`   // Message name defined in document
	Fields      []Field      `json:"fields"` // Message fields
	Position    Position     `json:"position"`
	Annotations []Annotation `json:"annotations"`
}

type Field struct {
	Name        string       `json:"name"`                 // Field name
	Description string       `json:"description"`          // Description
	Type        string       `json:"type"`                 // String representation of type
	Message     *string      `json:"message,omitempty"`    // Name of message used for type
	Deps        []int64      `json:"deps"`                 // Dependencies of dependents
	Deprecated  *Deprecated  `json:"deprecated,omitempty"` // Field is deprecated if this field is not nil
	Position    Position     `json:"position"`
	Annotations []Annotation `json:"annotations"`
	ConstGroup  *string      `json:"constGroup,omitempty"` // Name of const group used for type
}

type ConstGroup struct {
	Name        string       `json:"name"`   // Const group name
	Type        string       `json:"type"`   // Values type: string or int
	Values      []ConstValue `json:"values"` // Const group values
	Deps        []int64      `json:"deps"`   // Dependencies or dependents
	Position    Position     `json:"position"`
	Annotations []Annotation `json:"annotations"`
	Typed       bool         `json:"typed"`
}

type ConstValue struct {
	Name        string       `json:"name"`        // Const value name
	Description string       `json:"description"` // Description
	IntValue    *int64       `json:"intValue,omitempty"`
	StringValue *string      `json:"stringValue,omitempty"`
	Deprecated  *Deprecated  `json:"deprecated,omitempty"` // Const value is deprecated if this field is not nil
	Deps        []int64      `json:"deps"`                 // Dependencies or dependents
	Annotations []Annotation `json:"annotations"`
	Position    Position     `json:"position"`
}

type UpdateRepository struct {
	JsonSchema *string
	FieldInfo  map[string]models.FieldInfo
	MethodName *string
	MethodType *string
	Url        *models.Url
	Headers    []models.Header
	Env        *string
}

type DatabusTopicInfo struct {
	TopicName   string
	Description *string
}

type UpdateBus struct {
	JsonSchema  *string
	Env         *string
	IsConsuming *bool
}

type DatabusParticipantsInfo struct {
	Owner     *GetBriefSchemaInfo
	Producers []GetBriefSchemaInfo
	Consumers []GetBriefSchemaInfo
}

type GetBriefSchemaInfo struct {
	ServiceName string
	Owner       bool
	IsConsumer  bool
}
