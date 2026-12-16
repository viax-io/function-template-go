# Go Cloud Events Function

Welcome to your new Go function project! The boilerplate function code can
be found in [`function.go`](./function.go). This function is meant to respond to
[Cloud Events](https://cloudevents.io/).

## Getting started

1. Set the name of your function in [`viax.yaml`](./viax.yaml).
2. Replace the example code in `handle` with your own.

The HTTP server, health checks and graceful shutdown are set up in
[`main.go`](./main.go).

## Local execution

Requires Go 1.27 or later.

```console
go run .
```

The function listens on port `8080`, or on the port set in the `PORT`
environment variable, and exposes three endpoints.

* `/` The endpoint for your function.
* `/health/readiness` The endpoint for a readiness health check
* `/health/liveness` The endpoint for a liveness health check

You can use `curl` to `POST` an event to the function endpoint:

```console
curl -i -X POST -d '{"name": "Tiger", "customerId": "0123456789"}' \
  -H'Content-type: application/json' \
  -H'Ce-id: 1' \
  -H'Ce-source: cloud-event-example' \
  -H'Ce-type: dev.knative.example' \
  -H'Ce-specversion: 1.0' \
  http://localhost:8080
```

The example function echoes the event data back in a new event. It responds with
`HTTP 400 Bad Request` if the event data is missing or cannot be parsed as a
`Customer`, and with `HTTP 415 Unsupported Media Type` if the request is not a
CloudEvent.

## Handle Signature

```go
func handle(ctx context.Context, event cloudevents.Event) (*cloudevents.Event, cloudevents.Result)
```

* Return an event to send it back to the caller as the response. Its `id`,
  `source` and `type` must be set.
* Return `nil, nil` for an empty response.
* Return `nil, cloudevents.NewHTTPResult(status, message)` to respond with a
  specific HTTP status code.

See the [CloudEvents Go SDK](https://cloudevents.github.io/sdk-go/) for other
supported signatures.

### Health Checks

Both health checks respond with `200 OK` while the server is running. If your
function depends on other services, replace `healthy` with your own checks.

## Testing

This function project includes a [unit test](./function_test.go) and an
[integration test](./integration_test.go).

```console
go test ./...
```

## Packaging

```console
./build.sh
```

This checks that the function compiles and creates `fn.zip` with its sources.
The binary is built by the viax platform, for the `runtime` set in `viax.yaml`.
