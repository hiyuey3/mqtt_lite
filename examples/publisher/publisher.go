package main

import (
	"fmt"
	"log"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

func main() {
	opts := mqtt.NewClientOptions()
	opts.AddBroker("tcp://localhost:1883")
	opts.SetClientID("example_publisher")
	opts.SetUsername("admin")
	opts.SetPassword("admin123")

	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		log.Fatal(token.Error())
	}

	fmt.Println("Connected to MQTT broker")

	for i := 0; i < 10; i++ {
		message := fmt.Sprintf("Message %d", i)
		topic := fmt.Sprintf("test/message")
		qos := byte(1)

		token := client.Publish(topic, qos, false, message)
		token.Wait()

		if token.Error() != nil {
			log.Printf("Publish error: %v", token.Error())
		} else {
			fmt.Printf("Published: %s to %s\n", message, topic)
		}

		time.Sleep(1 * time.Second)
	}

	client.Disconnect(250)
	fmt.Println("Disconnected")
}
