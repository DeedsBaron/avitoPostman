package databus

type testMsgIntegration struct {
	IntVal    int64  `json:"intVal"`
	StringVal string `json:"stringVal"`
}

func (*testMsgIntegration) ConsumeSchema__() string { return "test_message" }

func (*testMsgIntegration) ProduceSchema__() string { return "test_message" }

type testMsgConsumer struct {
	ID int64 `json:"id"`
}

func (c *testMsgConsumer) ConsumeSchema__() string { return "consumer.test_message" }

type testMsgProducer struct {
	ID int64 `json:"id"`
}

func (c *testMsgProducer) ProduceSchema__() string { return "producer.test_message" }
