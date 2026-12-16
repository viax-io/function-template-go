package main

import (
	"context"
	"log"
	"net/http"

	cloudevents "github.com/cloudevents/sdk-go/v2"
	"github.com/google/uuid"
)

// Customer is the payload this example expects in the event data.
// Replace it with your own type.
type Customer struct {
	Name       string `json:"name"`
	CustomerID string `json:"customerId"`
}

// handle is your CloudEvents function, invoked with each request. This is an
// example function which logs the incoming event and echoes the received event
// data to the caller.
//
// Return an event to send it back as the response, or nil for an empty
// response. Return cloudevents.NewHTTPResult to respond with a specific HTTP
// status code.
func handle(ctx context.Context, event cloudevents.Event) (*cloudevents.Event, cloudevents.Result) {
	// YOUR CODE HERE
	log.Printf("received event: id=%s type=%s source=%s", event.ID(), event.Type(), event.Source())

	if len(event.Data()) == 0 {
		return nil, cloudevents.NewHTTPResult(http.StatusBadRequest, "event has no data")
	}
	var customer Customer
	if err := event.DataAs(&customer); err != nil {
		return nil, cloudevents.NewHTTPResult(http.StatusBadRequest, "invalid event data: %w", err)
	}

	// respond with a new CloudEvent
	resp := cloudevents.NewEvent()
	resp.SetID(uuid.NewString())
	resp.SetSource("function.eventViewer")
	resp.SetType("echo")
	if err := resp.SetData(cloudevents.ApplicationJSON, customer); err != nil {
		return nil, cloudevents.NewHTTPResult(http.StatusInternalServerError, "failed to set response data: %w", err)
	}
	return &resp, nil
}
