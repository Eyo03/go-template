package kafka

import (
	"fmt"
	"sync"
	"os"
	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
)

var (
	once          sync.Once
	kafkaBroker   = os.Getenv("KAFKA_BOOTSTRAP_SERVER")
	producer      *kafka.Producer
	producerError error
)

func getKafkaProducer() (*kafka.Producer, error) {
	once.Do(func() {
		producer, producerError = kafka.NewProducer(&kafka.ConfigMap{
			"bootstrap.servers": kafkaBroker,
		})
		if producerError != nil {
			panic(producerError)
		}
		fmt.Println("Kafka producer initialized")
		fmt.Println("")
		fmt.Println("")
	})

	return producer, producerError
}

 func SendMessage(messages string) {
	p, err := getKafkaProducer()
	if err != nil {
		panic(err)
	}

	// defer p.Close()

	// Delivery report handler for produced messages
	go func() {
		for e := range p.Events() {
			switch ev := e.(type) {
			case *kafka.Message:
				if ev.TopicPartition.Error != nil {
					fmt.Printf("Delivery failed: %v\n", ev.TopicPartition)
				} 
			}
		}
	}()

	// Produce messages to topic (asynchronously)
	topic := os.Getenv("KAFKA_COMPLETE_TOPIC")
	data := []byte(messages)
	p.Produce(&kafka.Message{
		TopicPartition: kafka.TopicPartition{Topic: &topic, Partition: kafka.PartitionAny},
		Value:          data,
	}, nil)

	// Wait for message deliveries before shutting down
	// p.Flush(15 * 1000)

	// p.Close()
}