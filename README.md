# Waltrack Go SDK

The official Go SDK for the [Waltrack](https://www.waltrack.dev) Walmart price tracking API.

Track Walmart prices and products with a scheduled watchlist, price history and alerts.

The SDK exposes **9 typed methods**, one per documented endpoint, plus `ClearTargetPrice()` and a generic `Request()`. It has no dependencies outside the standard library.

## Requirements

- Go 1.22 or newer

## Installation

```sh
go get github.com/waltrack/waltrack-go
```

## Get your API key

[Sign up for Waltrack](https://www.waltrack.dev/signup) or sign in, then copy your API key from the [dashboard](https://www.waltrack.dev/app). `NewClient("", nil)` reads the `WALTRACK_API_KEY` environment variable.

## Quick start

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/waltrack/waltrack-go"
)

func main() {
	client, err := waltrack.NewClient("", nil) // reads WALTRACK_API_KEY
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	response, err := client.SearchWalmart(ctx, &waltrack.SearchWalmartParams{Query: "air fryer"})
	if err != nil {
		log.Fatal(err)
	}
	data, err := response.Map()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(data)
}
```

Parameter structs mirror the [API reference](https://www.waltrack.dev/docs). Required fields are plain values; optional fields are pointers — use `waltrack.String`, `waltrack.Float`, `waltrack.Int` and `waltrack.Bool`.

Decode into your own types with `response.Decode(&value)`.

## HTTP methods

Each method uses the HTTP verb of its endpoint. `GET` and `DELETE` send parameters in the query string; `POST` and `PATCH` send them as a JSON body, except `wait` on `/products/{id}/check`, which stays in the query string. Null values are never sent; to remove a product's target price, call `client.ClearTargetPrice(ctx, id)`, which sends `PATCH /products/{id}` with `{"target_price": null}`.

## Any endpoint

```go
response, err := client.Request(ctx, "GET", "/account", nil)
```

## Errors

```go
response, err := client.SearchWalmart(ctx, &waltrack.SearchWalmartParams{Query: "air fryer"})
if apiError, ok := waltrack.IsAPIError(err); ok {
	log.Printf("HTTP %d %s: %s", apiError.StatusCode, apiError.Code, apiError.Message) // e.g. 402 insufficient_credits
}
```

| Error | When |
| --- | --- |
| `*ConfigurationError` | Missing API key, invalid options or unsupported method. |
| `*SerializationError` | A required parameter is missing or a value can't be sent. |
| `*TransportError` | Network failure, timeout or cancelled context (`errors.Is(err, context.DeadlineExceeded)`). |
| `*APIError` | Non-2xx status (`StatusCode`, `Message`, `Code`, `Response`). `Code` is the API's `error.code`, such as `insufficient_credits`, `product_limit` or `not_found` (empty when absent). |
| `*ResponseDecodingError` | A success response could not be decoded. |

## Retries

Requests are retried up to 3 times after a network error, a `408`, `500`, `502`, `503` or `504`. Other statuses, such as `400`, `401`, `402`, `404` or `429`, and client-side timeouts are not retried: the API's rate limits last until the hour (or the day) is over, and on the free plan every retry would count as a request. The delay starts at 1 second and grows 1.5× per retry (capped at 30 seconds); a `Retry-After` header wins.

```go
client, err := waltrack.NewClient("", &waltrack.ClientOptions{
	MaxRetries: 5,                      // negative disables retries
	RetryDelay: 500 * time.Millisecond,
})

// or for one request
response, err := client.SearchWalmart(ctx, &waltrack.SearchWalmartParams{Query: "air fryer"}, waltrack.WithMaxRetries(0))
```

## Batch requests

`waltrack.Batch` runs a function per item with at most 10 calls in flight and returns one `BatchResult` per item, in input order. A failing item never stops the others.

```go
inputs := []string{"air fryer", "wireless earbuds", "robot vacuum"}
results := waltrack.Batch(ctx, inputs, 5, func(ctx context.Context, value string) (*waltrack.Response, error) {
	return client.SearchWalmart(ctx, &waltrack.SearchWalmartParams{Query: value})
})
for _, result := range results {
	if result.Err != nil {
		log.Printf("%s: %v", inputs[result.Index], result.Err)
		continue
	}
	fmt.Println(string(result.Value.Body))
}
```

| Constant | Default | Description |
| --- | --- | --- |
| `DefaultConcurrency` | `10` | Tasks run at the same time by batch |
| `DefaultTimeout` | `120 * time.Second` | Request timeout |
| `MaxRetries` | `3` | Retry attempts after a network error, a 408/5xx |
| `RetryBackoffFactor` | `1.5` | Exponential backoff multiplier |
| `DefaultRetryDelay` | `time.Second` | Delay before the first retry |

## Timeouts and custom HTTP clients

```go
client, err := waltrack.NewClient("", &waltrack.ClientOptions{
	Timeout:    60 * time.Second, // default 120 s; negative disables
	HTTPClient: &http.Client{Transport: myTransport},
})
```

Every method also honours the deadline and cancellation of the `context.Context` you pass.

## Endpoints

9 methods, generated from the [OpenAPI document](https://www.waltrack.dev/openapi.json), and `ClearTargetPrice`.

| Method | HTTP | Description |
| --- | --- | --- |
| `CheckProduct` | POST `/products/{id}/check` | Asks for a check right away (1 credit), at most once per 5 minutes; earlier calls return the product unchanged. A paused product has to be… |
| `ClearTargetPrice` | PATCH `/products/{id}` | Removes the product's target price: sends `{"target_price": null}`, which `UpdateProduct` cannot. |
| `DeleteProduct` | DELETE `/products/{id}` | Removes the product and its price history. |
| `GetAccount` | GET `/account` | Your plan, the credits left (monthly allowance and packs), how many products you track and the credits they use per month, the credits each… |
| `GetItemHistory` | GET `/history` | Every price Waltrack read for an item ID on a marketplace over the period, whoever tracks it, oldest first, with the lowest, highest and av… |
| `GetProduct` | GET `/products/{id}` | The product's latest state and every price read of the period, oldest first. The history covers every read of this item ID on this marketpl… |
| `ListProducts` | GET `/products` | Your watchlist, newest first, with each product's latest state and its recent prices (trend). Filter with item_id (and marketplace) to know… |
| `SearchWalmart` | GET `/search` | Walmart search results (sponsored included), to find the item ID of a product. Free, limited to 30 searches per hour. |
| `TrackProduct` | POST `/products` | Adds an item ID, a Walmart link or a short link (walmrt.us) to your watchlist. The first check runs in the background within seconds (check… |
| `UpdateProduct` | PATCH `/products/{id}` | Target price, drop alerts, check interval, or pause. Send only what changes. On the free plan, alerts (price drop, back in stock, target pr… |

## All Waltrack SDKs

| SDK | Package | Install |
| --- | --- | --- |
| Node.js | [`@waltrack/sdk`](https://www.npmjs.com/package/@waltrack/sdk) | `npm install @waltrack/sdk` |
| Python | [`waltrack`](https://pypi.org/project/waltrack/) | `pip install waltrack` |
| Go | [`waltrack-go`](https://pkg.go.dev/github.com/waltrack/waltrack-go) | `go get github.com/waltrack/waltrack-go` |
| .NET | [`Waltrack`](https://www.nuget.org/packages/Waltrack) | `dotnet add package Waltrack` |
| Ruby | [`waltrack`](https://rubygems.org/gems/waltrack) | `gem install waltrack` |
| PHP | [`waltrack/sdk`](https://packagist.org/packages/waltrack/sdk) | `composer require waltrack/sdk` |
| Java | [`waltrack-java`](https://github.com/waltrack/waltrack-java) | build from source, see its README |
| CLI | [`@waltrack/cli`](https://www.npmjs.com/package/@waltrack/cli) | `npm install -g @waltrack/cli` |
| MCP server | [`@waltrack/mcp`](https://www.npmjs.com/package/@waltrack/mcp) | `npx -y @waltrack/mcp` |

## Trademarks

Walmart® is a registered trademark of Walmart Apollo, LLC. Waltrack is not affiliated with, endorsed or sponsored by Walmart.

## License

MIT — see [LICENSE](LICENSE).
