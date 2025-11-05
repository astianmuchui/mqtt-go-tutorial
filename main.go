package main

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/joho/godotenv"

)

var MqttOnConnectHandler mqtt.OnConnectHandler = func(client mqtt.Client) {

	fmt.Println("MQTT Broker Connected")
	Subscribe("#", client, 2)
}

var MqttConnectionLostHandler mqtt.ConnectionLostHandler = func(client mqtt.Client, err error) {

	fmt.Printf("\nConnection to host lost: %v\n", err)

}

var MessagePubHandler mqtt.MessageHandler = func(client mqtt.Client, msg mqtt.Message) {

	fmt.Printf("Received message: %s from topic: %s\n", msg.Payload(), msg.Topic())

}

func NewTLSConfig() *tls.Config {

	certpool := x509.NewCertPool()
	ca_cert, err := os.ReadFile("certs/ca.crt")

	if err != nil {
		log.Fatal("Unable to read ca.crt")
	}

	certpool.AppendCertsFromPEM(ca_cert)

	clientKeyPair, err := tls.LoadX509KeyPair("certs/client.crt", "certs/client.key")

	if err != nil {
		panic(err)
	}

	var config *tls.Config = &tls.Config{
		RootCAs:            certpool,
		InsecureSkipVerify: false,
		Certificates:       []tls.Certificate{clientKeyPair},
	}

	return config
}

func ConnectToBroker(broker string, port int, persistent bool) mqtt.Client {

	opts := mqtt.NewClientOptions()
	opts.AddBroker(fmt.Sprintf("mqtt://%s:%d", broker, port))

	opts.SetClientID(os.Getenv("MQTT_CLIENT_ID"))
	opts.SetUsername(os.Getenv("MQTT_USERNAME"))
	opts.SetPassword(os.Getenv("MQTT_PASSWORD"))

	opts.SetAutoReconnect(true)
	opts.SetConnectRetry(true)

	opts.SetKeepAlive(2000 * time.Second)
	opts.SetCleanSession(persistent)
	opts.SetConnectTimeout(2 * time.Second)

	opts.WillQos = 2
	opts.SetWill("/disconnect", "Broker Disconnected", opts.WillQos, false)

	opts.SetTLSConfig(NewTLSConfig())

	opts.OnConnect = MqttOnConnectHandler
	opts.OnConnectionLost = MqttConnectionLostHandler
	opts.SetDefaultPublishHandler(MessagePubHandler)

	client := mqtt.NewClient(opts)

	if token := client.Connect(); token.Wait() && token.Error() != nil {
		panic(token.Error())
	}

	return client
}

func Subscribe(topic string, client mqtt.Client, qos byte) error {

	token := client.Subscribe(topic, qos, nil)
	token.Wait()

	if token.Error() != nil {
		return token.Error()
	}
	return nil
}


func Publish(topic string, client mqtt.Client, message interface{}, qos byte) error {

	token := client.Publish(topic, qos, false, message)
	if token.Wait() && token.Error() != nil {
		return token.Error()
	}
	return nil
}

func init() {
	err := godotenv.Load()
	if err != nil {
		panic("Unable to load environment variables")
	}
}

func main() {
	fmt.Println("Connecting to Broker .......")

	broker := os.Getenv("MQTT_HOST")
	port, err := strconv.Atoi(os.Getenv("MQTT_PORT"))

	if err != nil {
		port = 1883
	}

	persistent := true

	client := ConnectToBroker(broker, port, persistent)
	defer client.Disconnect(2500)

	if err := Publish("devices/test", client, "hello from mqtt-go-tutorial", 1); err != nil {
		fmt.Printf("publish error: %v\n", err)
	}

	time.Sleep(20 * time.Second)
}