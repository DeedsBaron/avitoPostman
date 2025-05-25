package models

const (
	BusTypeDatabus = "databus"
	BusTypeQueues  = "queues"
)

type FavouriteBusFilter struct {
	BusType *string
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
}

type ProduceInfo struct {
	Env       string
	TopicName string
	Messages  []ProduceMessage
	StopOnErr bool
}

type ProduceMessage struct {
	Key     *string
	Payload string
}
