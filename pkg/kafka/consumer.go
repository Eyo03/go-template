package kafka

import (
    "fmt"
	"time"
    "os"
    "github.com/confluentinc/confluent-kafka-go/v2/kafka"
)

func StartConsumer(executor func(k *kafka.Message, e error)){

    c, err := kafka.NewConsumer(&kafka.ConfigMap{
		"bootstrap.servers": os.Getenv("KAFKA_BOOTSTRAP_SERVER"),
		"group.id":          os.Getenv("KAFKA_GROUP_ID"),
		"auto.offset.reset": os.Getenv("KAFKA_OFFSET_RESET"),
	})

	if err != nil {
		panic(err)
	}

	c.Subscribe(os.Getenv("KAFKA_TOPIC"), nil)

	run := true
	for run {

		msg, err := c.ReadMessage(time.Second)
		if err == nil {
			executor(msg, err)
		} else if !err.(kafka.Error).IsTimeout() {
			fmt.Printf("Consumer error: %v (%v)\n", err, msg)
		}
	}

    c.Close()
}

