<div align="center">
 
# onceprobe
 
**Prove that your operation is idempotent, before production does it for you.**
 
[![Go Reference](https://pkg.go.dev/badge/github.com/Adikrichy/onceprobe.svg)](https://pkg.go.dev/github.com/Adikrichy/onceprobe)
[![Go Report Card](https://goreportcard.com/badge/github.com/Adikrichy/onceprobe)](https://goreportcard.com/report/github.com/Adikrichy/onceprobe)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
 
</div>
 
onceprobe is a Go testing library. It calls your operation many times, in parallel and again as retries, and checks that the side effects happened **only once**.
 
## Why
 
A customer pays, the network drops, and the app sends the request again.
The response looks fine, but the customer was charged twice for one item.
 
```mermaid
sequenceDiagram
    participant App
    participant API
    participant DB
    App->>API: POST /orders (key-123)
    API->>DB: insert order
    API--xApp: response lost
    App->>API: POST /orders (key-123), retry
    API->>DB: insert order again
    API->>App: 200 OK
    Note over DB: 2 orders, 1 customer
```
 
A test that only looks at the response will pass. onceprobe looks at the side effects, so it catches the duplicate.
 
## Install
 
```sh
go get github.com/Adikrichy/onceprobe
```
 
## Quick start
 
```go
package orders_test
 
import (
	"context"
	"testing"
 
	"github.com/Adikrichy/onceprobe"
)
 
func TestCreateOrder_IsIdempotent(t *testing.T) {
	err := onceprobe.Check(context.Background(), onceprobe.Case{
		Parallel: 10, // 10 calls at the same time
		Retries:  2,  // then 2 more, one by one
		Attempt: func(ctx context.Context, retry bool) error {
			return createOrder(ctx, "key-123")
		},
		Effects: []onceprobe.Effect{
			{Name: "orders", Want: 1, Count: countOrders},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
}
```
 
`createOrder` and `countOrders` are your own functions: one runs the operation, the other counts its side effects, for example rows in a table.
 
If the handler does not protect against duplicates, the test fails:
 
```text
effect failed: effect orders: got delta 12, want 1
```
 
12 calls created 12 orders. There should be one.
 
## Options
 
| Field | What it does |
| --- | --- |
| `Parallel` | How many calls to start at the same time |
| `Retries` | How many more calls to make afterwards, one by one |
| `Wait` | The longest time to wait for the effect to appear |
| `Settle` | How long to keep watching for late duplicates |
 
> [!TIP]
> Use `Wait` and `Settle` when the side effect is asynchronous, for example when a queue worker writes the row after the response is sent.
 
## License
 
[MIT](LICENSE)
 