Golang Kafka Consumer
This is a simple Golang program for consuming messages from Kafka using the Confluent Kafka Go client.

Requirements
Go (v1.14 or newer)
Confluent Kafka Go client (v2 or newer)
Docker (v19 or newer)
Docker Compose (v1.28 or newer)
Installation

First, make sure that you have Go installed on your machine. If you do not have Go installed, you can download it from the official website: https://golang.org/dl/

Next, install the Confluent Kafka Go client by running the following command:
go get -u github.com/confluentinc/confluent-kafka-go/v2/kafka

Finally, make sure that you have Docker and Docker Compose installed on your machine. If you do not have these tools installed, you can download them from the official websites: https://www.docker.com/ and https://docs.docker.com/compose/install/

Usage
To use this program, you can run it locally on your machine, or run it inside a Docker container.

Running Locally
To run the program locally, set the following environment variables:

KAFKA_BOOTSTRAP_SERVER: the Kafka bootstrap server (e.g., "localhost:9092")
KAFKA_GROUP_ID: the Kafka consumer group ID (e.g., "my-group")
KAFKA_OFFSET_RESET: the Kafka offset reset policy (e.g., "earliest")
KAFKA_TOPIC: the Kafka topic to consume messages from (e.g., "my-topic")

The consumer will continuously read messages from the specified Kafka topic until the program is stopped.

Running with Docker Compose
To run the program inside a Docker container, you can use the included docker-compose.yaml file. This file defines four services: zookeeper, kafka, kafkacat, and consumer.

The kafka service uses the wurstmeister/kafka Docker image, which provides a pre-configured Kafka broker. The kafkacat service uses the edenhill/kafkacat Docker image, which provides a command-line utility for interacting with Kafka. The consumer service uses the golang:latest Docker image, which includes the Go runtime.

To start the services, navigate to the directory containing the docker-compose.yaml file and run the following command:

docker-compose up or docker-compose up -d (detached mode)

This will start the Zookeeper, Kafka, and Kafkacat services in the background. The consumer service will start and run the StartConsumer() function.

If you are not running on detach mode, yo can stop the services by pressing Ctrl+C in the terminal window where docker-compose is running.