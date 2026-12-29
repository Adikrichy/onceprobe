# onceprobe

A Go testing library that checks whether your operation is idempotent:
no matter how many times it is called, its side effects happen only once.

## Why

A customer pays, the network drops, and the app sends the request again.
The response looks fine, but the customer was charged twice for one item.
onceprobe catches this in your tests, before it reaches production.

## Install

```sh
go get github.com/Adikrichy/onceprobe
```

## Example

func TestCreateOrder_IsIdempotent(t *testing.T){
    err := onceprobe.Check(context.Background(), onceprobe.Case{
        Parallel: 10,
        Retries: 2,
        Attempt: func(ctx context.Context, retry bool) error {
            return createOrder(ctx, "key-123")
        },
        Effects: []onceprobe.Effect{
            {Name: "orders", Want:1, Count: countOrders},
        },
    })
    if err != nil{
        t.Fatal(err)
    }
}

If the handler does not protect against duplicates, the test fails:

```
effect failed: effect orders: got delta 12, want 1
```

## Options

- `Parallel`: how many calls to start at the same time
- `Retries`: how many more calls to make afterwards, one by one
- `Wait`: the longest time to wait for the effect to appear
- `Settle`: how long to keep watching for late duplicates

## License

MIT