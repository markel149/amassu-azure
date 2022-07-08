package main

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"time"

	uuid "github.com/satori/go.uuid"

	MQTT "github.com/eclipse/paho.mqtt.golang"
)

func NewTLSConfig() *tls.Config {
	// Import trusted certificates from CAfile.pem.
	// Alternatively, manually add CA certificates to
	// default openssl CA bundle.
	certpool := x509.NewCertPool()
	pemCerts, err := ioutil.ReadFile(os.Getenv("CA_CERT"))
	if err == nil {
		certpool.AppendCertsFromPEM(pemCerts)
	}

	// Import client certificate/key pair
	cert, err := tls.LoadX509KeyPair(os.Getenv("CLIENT_CERT"), os.Getenv("CLIENT_KEY"))
	if err != nil {
		panic(err)
	}

	// Just to print out the client certificate..
	cert.Leaf, err = x509.ParseCertificate(cert.Certificate[0])
	if err != nil {
		panic(err)
	}

	// Create tls.Config with desired tls properties
	return &tls.Config{
		// RootCAs = certs used to verify server cert.
		RootCAs: certpool,
		// ClientAuth = whether to request cert from server.
		// Since the server is set up for SSL, this happens
		// anyways.
		ClientAuth: tls.NoClientCert,
		// ClientCAs = certs used to validate client cert.
		ClientCAs: nil,
		// InsecureSkipVerify = verify that cert contents
		// match server. IP matches what is in cert etc.
		InsecureSkipVerify: true,
		// Certificates = list of certs client sends to server.
		Certificates: []tls.Certificate{cert},
	}
}

var f MQTT.MessageHandler = func(client MQTT.Client, msg MQTT.Message) {
	fmt.Printf("TOPIC: %s\n", msg.Topic())
	fmt.Printf("MSG: %s\n", msg.Payload())
}

func main() {
	tlsconfig := NewTLSConfig()
	reqId := uuid.NewV4().String()
	azureEndpoint := os.Getenv("AZURE_ENDPOINT")
	dpsEndpoint := os.Getenv("AZURE_PROV_ENDPOINT")
	deviceId := os.Getenv("DEVICE_ID")
	scopeId := os.Getenv("SCOPE_ID")
	fmt.Println("")
	fmt.Println("Azure endpoint:", azureEndpoint)
	fmt.Println("Azure DPS global endpoint:", dpsEndpoint)
	fmt.Println("Device ID:", deviceId)
	fmt.Println("Scope ID:", scopeId)
	fmt.Println("Request ID:", reqId)
	fmt.Println("========================================================================")

	//Connection to DPS
	opts := MQTT.NewClientOptions()
	broker := "tls://" + dpsEndpoint + ":8883"
	opts.AddBroker(broker)
	opts.SetClientID(deviceId).SetTLSConfig(tlsconfig)
	opts.SetDefaultPublishHandler(f)
	username := scopeId + "/registrations/" + deviceId + "/api-version=2019-03-31"
	opts.SetUsername(username)

	// Start the connection to DPS
	c := MQTT.NewClient(opts)
	if token := c.Connect(); token.Wait() && token.Error() != nil {
		fmt.Println(token.Error())
		panic(token.Error())
	}
	fmt.Println("")
	fmt.Println("Connected:", c.IsConnected())

	type registerPay struct {
		RegistrationId string `json:"registrationId"`
	}
	// Subscribe to the registration respons etopic filter.
	if token := c.Subscribe("$dps/registrations/res/#", 0, f); token.Wait() && token.Error() != nil {
		fmt.Println(token.Error())
	}
	// Register device
	registerPayload, _ := json.Marshal(registerPay{
		RegistrationId: deviceId,
	})
	registerTopic := "$dps/registrations/PUT/iotdps-register/?$rid=" + reqId
	c.Publish(registerTopic, 1, false, registerPayload)
	fmt.Println("Message published")
	fmt.Println("========================================================================")

	// Wait for device to register
	time.Sleep(5 * time.Second)
	c.Disconnect(250)

	//Connection to IoT Hub
	opts2 := MQTT.NewClientOptions()
	opts2.AddBroker("tls://" + azureEndpoint + ":8883")
	opts2.SetClientID(deviceId).SetTLSConfig(tlsconfig)
	opts2.SetDefaultPublishHandler(f)
	opts2.SetUsername(azureEndpoint + "/" + deviceId + "/?api-version=2018-06-30")
	//opts2.SetPassword("None")

	// Start the connection to IoTHub
	c2 := MQTT.NewClient(opts2)
	if token := c2.Connect(); token.Wait() && token.Error() != nil {
		fmt.Println(token.Error())
		panic(token.Error())
	}

	type samplePayload struct {
		Hello string `json:"hello"`
	}
	text, _ := json.Marshal(samplePayload{
		Hello: "Lamassu Microsoft Azure IoT Hub test",
	})
	//topic := "messages/events/"
	a := "hello"
	fmt.Println(a)
	topic := "devices/" + deviceId + "/messages/events/"
	fmt.Println("Event payload: ", string(text))
	fmt.Println("Event topic: ", topic)
	// for true {
	c2.Publish(topic, 1, false, text)
	fmt.Println("Message published")
	// }
	c2.Disconnect(250)

}
