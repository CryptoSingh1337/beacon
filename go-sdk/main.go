package main

import (
	"log"
	"os"
	"os/signal"

	"github.com/centrifugal/centrifuge-go"
)

const unauthorizedCode = 1

func main() {
	config := Config{
		BeaconUrl:      env("BEACON_URL", "http://localhost:9090"),
		CentrifugoUrl:  env("BEACON_CENTRIFUGO_URL", "ws://localhost:8000/connection/websocket"),
		ApiKey:         required("BEACON_API_KEY"),
		ProjectKey:     required("BEACON_PROJECT_KEY"),
		EnvironmentKey: required("BEACON_ENVIRONMENT_KEY"),
	}
	flags := NewSync(config)
	tokens, err := flags.currentTokens()
	if err != nil {
		log.Fatalf("Can't start: %v", err)
	}

	client := centrifuge.NewJsonClient(config.CentrifugoUrl, centrifuge.Config{GetToken: flags.connectionToken})
	defer client.Close()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)

	client.OnConnecting(func(e centrifuge.ConnectingEvent) {
		log.Printf("Connecting: %d (%s)", e.Code, e.Reason)
	})
	client.OnConnected(func(e centrifuge.ConnectedEvent) {
		log.Printf("Connected with ID %s", e.ClientID)
	})
	client.OnDisconnected(func(e centrifuge.DisconnectedEvent) {
		log.Printf("Disconnected: %d (%s)", e.Code, e.Reason)
		if e.Code == unauthorizedCode {
			stop <- os.Interrupt
		}
	})
	client.OnError(func(e centrifuge.ErrorEvent) {
		log.Printf("Error: %v", e.Error)
	})

	sub, err := client.NewSubscription(tokens.Channel, centrifuge.SubscriptionConfig{
		GetToken: flags.subscriptionToken,
		GetState: flags.loadState,
	})
	if err != nil {
		log.Fatal(err)
	}
	sub.OnSubscribed(func(e centrifuge.SubscribedEvent) {
		log.Printf("Subscribed to %s (was recovering: %t, recovered: %t)", tokens.Channel, e.WasRecovering, e.Recovered)
	})
	sub.OnUnsubscribed(func(e centrifuge.UnsubscribedEvent) {
		log.Printf("Unsubscribed: %d (%s)", e.Code, e.Reason)
		if e.Code == unauthorizedCode {
			stop <- os.Interrupt
		}
	})
	sub.OnError(func(e centrifuge.SubscriptionErrorEvent) {
		log.Printf("Subscription error: %v", e.Error)
	})
	sub.OnPublication(flags.applyPublication)

	if err := sub.Subscribe(); err != nil {
		log.Fatal(err)
	}
	if err := client.Connect(); err != nil {
		log.Printf("First connection attempt failed, retrying: %v", err)
	}
	<-stop
}

func env(name string, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func required(name string) string {
	value := os.Getenv(name)
	if value == "" {
		log.Fatalf("%s is required", name)
	}
	return value
}
