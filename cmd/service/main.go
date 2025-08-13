package main

import (
	kAPI "pluk.platform.services/go-kafka/pkg/kafka"
	kProcessor "pluk.platform.services/go-kafka/internal/processors"
)

func main() {

	kAPI.StartConsumer(kProcessor.MessageProcessor)

}
