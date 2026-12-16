package main

import (
	"context"
	"errors"
	"net/http"
	"testing"

	cloudevents "github.com/cloudevents/sdk-go/v2"
	cehttp "github.com/cloudevents/sdk-go/v2/protocol/http"
)

func newTestEvent(t *testing.T, data any) cloudevents.Event {
	t.Helper()
	event := cloudevents.NewEvent()
	event.SetID("01234")
	event.SetType("com.example.cloudevents.test")
	event.SetSource("/test")
	if data != nil {
		if err := event.SetData(cloudevents.ApplicationJSON, data); err != nil {
			t.Fatal(err)
		}
	}
	return event
}

func TestHandleValidEvent(t *testing.T) {
	want := Customer{Name: "tiger", CustomerID: "01234"}

	resp, result := handle(context.Background(), newTestEvent(t, want))
	if result != nil {
		t.Fatalf("unexpected result: %v", result)
	}
	if err := resp.Validate(); err != nil {
		t.Fatalf("response is not a valid CloudEvent: %v", err)
	}
	if resp.Type() != "echo" || resp.Source() != "function.eventViewer" {
		t.Errorf("got type=%q source=%q", resp.Type(), resp.Source())
	}
	var got Customer
	if err := resp.DataAs(&got); err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("got data %+v, want %+v", got, want)
	}
}

func TestHandleInvalidData(t *testing.T) {
	for name, data := range map[string]any{"missing": nil, "wrong type": "not a customer"} {
		t.Run(name, func(t *testing.T) {
			resp, result := handle(context.Background(), newTestEvent(t, data))
			if resp != nil {
				t.Errorf("unexpected response: %v", resp)
			}
			var httpResult *cehttp.Result
			if !errors.As(result, &httpResult) || httpResult.StatusCode != http.StatusBadRequest {
				t.Errorf("got result %v, want HTTP 400", result)
			}
		})
	}
}
