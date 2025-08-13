package processors

import (
	"os"
	"encoding/json"
	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	k "pluk.platform.services/go-kafka/pkg/kafka"
    "fmt"

)


func MessageProcessor(message *kafka.Message, err error){

	if err == nil {
		result := make(map[string]interface{})
		result[os.Getenv("APPEND_TO_ORIG_MESSAGE_KEY")]= os.Getenv("APPEND_TO_ORIG_MESSAGE_VALUE")
		json.Unmarshal([]byte(string(message.Value)), &result)
		out, _ := json.Marshal(&result)
		k.SendMessage(string(out))
	} else if !err.(kafka.Error).IsTimeout() {
		fmt.Printf("Consumer error: %v (%v)\n", err, message)
	}

	
}
