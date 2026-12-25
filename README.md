# farazsms-go

**Faraz SMS** — فراز اس ام اس

- https://farazsms.com
- https://farazsms.com/price/
- https://docs.farazsms.com

A small, dependency-free Go client for the Faraz SMS web services. It uses only the Go standard library.

## Install

```bash
go get github.com/ghaffari273/farazsms-go
```

## Quick start

```go
package main

import (
	"fmt"
	"log"

	"github.com/ghaffari273/farazsms-go"
)

func main() {
	client := farazsms.New("YOUR_API_KEY")

	// Check the account balance.
	balance, err := client.Balance()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("balance:", balance)

	// Send a pattern (template) message.
	res, err := client.SendPattern(
		"pattern-code",
		"09120000000",
		map[string]string{"name": "Ali", "code": "12345"},
		"", // empty line uses the default line 90008361
	)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("sent:", res)
}
```

## API

- `New(apiKey string) *Client`
- `(*Client).Request(method, path string, body any) (map[string]any, error)` — low-level access to any endpoint
- `Balance()`, `Profile()`, `Lines()`
- `SendPattern(code, recipient string, attributes map[string]string, line string)`
- `SendSimple(text string, recipients []string, line string)`
- `SendVariable(text string, recipients []map[string]string, line string)`
- `SendOtp(recipient, pattern, token, varName, line string)`
- `CreatePattern(payload map[string]any)`, `Patterns()`
- `Inbox(page, limit int)`, `SendRequests()`, `Phonebooks()`, `Provinces()`, `NumberBanks()`

The base URL defaults to `https://api.iranpayamak.com`, requests carry the `Api-Key` header, and sends default to line `90008361` with `"number_format":"english"`. Full REST details are in the [Faraz SMS documentation](https://docs.farazsms.com).

## License

MIT — see [LICENSE](LICENSE).
