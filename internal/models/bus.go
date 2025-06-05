package models

const (
	BusTypeDatabus = "databus"
	BusTypeQueues  = "queues"
)

type FavouriteBusFilter struct {
	BusType     *string
	IsConsuming *bool
}

type BusInfo struct {
	BusType     string
	TopicName   string
	Description *string
	IsFavourite bool
}
type GetBriefSchemaInfo struct {
	ServiceName string
	Owner       bool
}

type BusAdditionalInfo struct {
	Owner     *GetBriefSchemaInfo
	Producers []GetBriefSchemaInfo
	Consumers []GetBriefSchemaInfo
	Schema    string
}

type FavouriteBusInfo struct {
	BusType     string
	TopicName   string
	Description *string
	Owner       *string
	Producers   []string
	Consumers   []string
	Schema      string
	IsConsuming bool
}

type ProduceInfo struct {
	Url       string
	TopicName string
	Messages  []ProduceMessage
	ClientID  string
	StopOnErr bool
}

type ConsumeInfo struct {
	BusType   string
	Url       string
	TopicName string
	Route     string
	Offset    string
	Limit     uint64
	Threads   int
	ClientID  string
}

type ProduceMessage struct {
	Key     *string
	Payload string
}

type ConsumeEvent struct {
	Payload   string
	Timestamp string
	Key       string
	TopicName string
}

type AppTomlInfo struct {
	DatabusUrl string
	AppName    string
}
