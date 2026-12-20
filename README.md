# Funnel Trace

Measure how many shopper journeys reach each checkout step in order.

**Go 1.22+** · Standard library · Subsequence matching

## Run it

```sh
go run . < example.json
go test ./...
```

The example covers out-of-order clicks. To try your own data, send one JSON object to standard input.

```json
{"steps":["view","cart","pay"],"journeys":[["view","cart","pay"],["cart","view"],["view","cart"]]}
```

The result is written to standard output.

```json
[3,2,1]
```

## How it works

Each journey represents one shopper in chronological order. Credit a step only after the previous one occurred. Ignore unrelated clicks and repeated events after completion. Counts align with the supplied steps.

Read [the implementation](funnel.go) and [the test cases](funnel_test.go) together. The tests also cover a repeated step and a missing funnel. Invalid input produces a message on standard error and a nonzero exit status.

## Try extending it

Compare funnels from mobile and desktop sessions.
