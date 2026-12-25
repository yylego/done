<!-- TEMPLATE (EN) BEGIN: BADGES -->

[![GitHub Workflow Status (branch)](https://img.shields.io/github/actions/workflow/status/yylego/done/release.yml?branch=main&label=BUILD)](https://github.com/yylego/done/actions/workflows/release.yml?query=branch%3Amain)
[![GoDoc](https://pkg.go.dev/badge/github.com/yylego/done)](https://pkg.go.dev/github.com/yylego/done)
[![Coverage Status](https://img.shields.io/coveralls/github/yylego/done/main.svg)](https://coveralls.io/github/yylego/done?branch=main)
[![Supported Go Versions](https://img.shields.io/badge/Go-1.22%2B-lightgrey.svg)](https://go.dev/)
[![GitHub Release](https://img.shields.io/github/release/yylego/done.svg)](https://github.com/yylego/done/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/yylego/done)](https://goreportcard.com/report/github.com/yylego/done)

<!-- TEMPLATE (EN) CLOSE: BADGES -->

# Done - Simple Error Handling in Go

**Done** lets you focus on the business logic without repetitive `if err != nil` patterns.

When you write logic:

```go
if err := run(); err != nil {
    panic(err)
}
```

Then you can use done:

```go
done.Done(run())
```

---

<!-- TEMPLATE (EN) BEGIN: LANGUAGE NAVIGATION -->

## CHINESE README

[中文说明](README.zh.md)

<!-- TEMPLATE (EN) CLOSE: LANGUAGE NAVIGATION -->

---

## Features

- **Eliminates boilerplate**: Replace verbose `if err != nil` blocks with concise function calls
- **Type-safe validation**: Built with Go generics to provide compile-time type checking and IDE support
- **Chainable operations**: Link validation calls into clean, readable code flow
- **Multiple return types**: Handle functions returning values, pointers, slices, maps, and more
- **Rich assertions**: Specialized validators covering numbers, strings, booleans, and collections
- **Focus on logic**: Keep error handling lightweight so business logic stands out

---

## Installation

```bash
go get github.com/yylego/done
```

---

## Usage

### Service Chain Validation

This example demonstrates three approaches: classic step-based validation, chained validation, and compact chained validation using done.

```go
package main

import (
	"fmt"

	"github.com/yylego/done"
)

func main() {
	// Classic approach with explicit checks
	fmt.Println(WithClassicErrorHandling())

	// Chained approach with done.VCE
	fmt.Println(WithChainedErrorHandling())

	// Compact chained approach
	fmt.Println(WithCompactChainedHandling())
}

// WithClassicErrorHandling demonstrates classic validation with explicit checks.
// Pros: Distinct and simple to debug; Cons: Verbose code.
func WithClassicErrorHandling() string {
	service, err := NewService()
	if err != nil {
		panic(err) // Handle errors at each step
	}
	client, err := service.GetClient()
	if err != nil {
		panic(err)
	}
	response, err := client.GetResponse()
	if err != nil {
		panic(err)
	}
	return response.Message
}

// WithChainedErrorHandling uses done.VCE to streamline validation in a chained fashion.
// Pros: Compact code; Cons: Debugging stacks can be challenging.
func WithChainedErrorHandling() string {
	service := done.VCE(NewService()).Nice()
	client := done.VCE(service.GetClient()).Nice()
	response := done.VCE(client.GetResponse()).Nice()
	return response.Message
}

// WithCompactChainedHandling shows the most compact form of chained validation.
// Pros: Concise code; Cons: Debugging is challenging.
func WithCompactChainedHandling() string {
	return done.VCE(
		done.VCE(
			done.VCE(
				NewService(),
			).Nice().GetClient(),
		).Nice().GetResponse(),
	).Nice().Message
}

// Service represents the main service in the chain.
type Service struct{}

// NewService creates a new Service instance.
func NewService() (*Service, error) {
	return &Service{}, nil
}

// GetClient returns a Client instance from this service.
func (s *Service) GetClient() (*Client, error) {
	return &Client{}, nil
}

// Client represents the intermediate client in the chain.
type Client struct{}

// GetResponse returns the Response containing the result message.
func (c *Client) GetResponse() (*Response, error) {
	return &Response{
		Message: "success", // Simulated success message
	}, nil
}

// Response represents the response containing the result.
type Response struct {
	Message string // Result message
}
```

⬆️ **Source:** [Source](internal/demos/demo3x/main.go)

### Chaining Operations

This example demonstrates two approaches to error handling: classic step-based validation and compact chained validation using done.

```go
package main

import (
	"fmt"
	"strconv"

	"github.com/pkg/errors"
	"github.com/yylego/done"
)

func main() {
	// Classic approach with explicit checks
	fmt.Println(WithClassicErrorHandling())

	// Compact chained approach
	fmt.Println(WithCompactChainedHandling())
}

// WithClassicErrorHandling demonstrates classic validation with explicit checks.
// Pros: Distinct and explicit; Cons: Verbose code.
func WithClassicErrorHandling() int64 {
	text, err := webFetch()
	if err != nil {
		panic(err) // Handle error at each step
	}
	num, err := parseNum(text)
	if err != nil {
		panic(err)
	}
	if num <= 0 {
		panic(errors.New("num must be positive"))
	}
	return num
}

// WithCompactChainedHandling uses done.VCE and done.VNE to provide concise validation.
// Pros: Compact code; Cons: Debugging can be challenging.
func WithCompactChainedHandling() int64 {
	// Chain methods to fetch, parse, and validate the value
	return done.VNE(
		parseNum(
			done.VCE(webFetch()).Nice(),
		),
	).Gt(0)
}

// webFetch simulates fetching a string value from a remote source.
func webFetch() (string, error) {
	return "100", nil // Simulated data fetch
}

// parseNum converts a string to an int64 value.
func parseNum(text string) (int64, error) {
	return strconv.ParseInt(text, 10, 64)
}
```

⬆️ **Source:** [Source](internal/demos/demo1x/main.go)

### Pointer Validation

This example demonstrates using done.VPE(...).Full() to check the error and ensure the result is not nil.

```go
package main

import (
	"errors"
	"fmt"

	"github.com/yylego/done"
)

func main() {
	// Classic approach: check results with explicit validation
	WithClassicErrorHandling()

	// Compact approach: use done.VPE(...).Full() to reduce boilerplate
	WithCompactErrorHandling()
}

// WithClassicErrorHandling demonstrates classic validation with explicit checks.
// Pros: Explicit and distinct; Cons: Verbose code.
func WithClassicErrorHandling() {
	account, err := fetchAccount()
	if err != nil {
		panic(err) // Check each step
	}
	if account == nil {
		panic(errors.New("account is nil")) // Validate account exists
	}
	config, err := fetchConfig()
	if err != nil {
		panic(err) // Check each step
	}
	if config == nil {
		panic(errors.New("config is nil")) // Validate config exists
	}
	fmt.Println(account, config) // Print both account and config
}

// WithCompactErrorHandling uses done.VPE(...).Full() to streamline validation.
// Pros: Concise code; Cons: Validation is implicit.
func WithCompactErrorHandling() {
	account := done.VPE(fetchAccount()).Full() // Checks the error, and that the result is not nil
	config := done.VPE(fetchConfig()).Full()   // Checks the error, and that the result is not nil
	fmt.Println(account, config)               // Print both account and config
}

// Account represents an account in the system.
type Account struct {
	ID   int    // Account ID
	Name string // Account name
}

// Config represents configuration settings.
type Config struct {
	Timeout int // Timeout in seconds
	Retries int // Retries on failure
}

// fetchAccount simulates fetching account data.
func fetchAccount() (*Account, error) {
	return &Account{
		ID:   1,
		Name: "Alice",
	}, nil
}

// fetchConfig simulates fetching config data.
func fetchConfig() (*Config, error) {
	return &Config{
		Timeout: 30,
		Retries: 3,
	}, nil
}
```

⬆️ **Source:** [Source](internal/demos/demo2x/main.go)

---

## Core Types

| Type                    | Description                                                                       |
| ----------------------- | --------------------------------------------------------------------------------- |
| **`Ve[V any]`**         | Wraps any value with error. Provides `Done`, `Must`, `Soft` to handle errors      |
| **`Vpe[V any]`**        | Wraps pointer with error. Validates non-nil with `Sure`, `Nice`, `Full`           |
| **`Vce[V comparable]`** | Wraps comparable value with error. Compares values using `Same`, `Diff`, `Equals` |
| **`Vse`**               | Wraps string with error. Checks content with `HasPrefix`, `HasSuffix`, `Contains` |
| **`Vne[V numType]`**    | Wraps number with error. Compares size with `Gt`, `Lt`, `Gte`, `Lte`              |
| **`Vbe`**               | Wraps boolean with error. Asserts true/false with `TRUE`, `FALSE`, `OK`, `NO`     |
| **`Vae[V any]`**        | Wraps slice with error. Checks emptiness and length with `Some`, `Have`, `Length` |
| **`Vme[K, V]`**         | Wraps map with error. Validates size and content with `Nice`, `Size`, `Len`       |

---

## Core Functions

| Function   | Description                                                                             |
| ---------- | --------------------------------------------------------------------------------------- |
| **`Done`** | Logs and panics with that same error if error exists, so `recover()` gets it back as is |
| **`Must`** | Logs and panics with the same error when non-nil, like `Done`; otherwise does nothing   |
| **`Soft`** | Logs warning without panic, continues execution                                         |
| **`Fata`** | Logs the error and terminates the process when an error exists                          |

### Panic Outcome

- **The error is not nil**: done writes a PANIC log that points at the line that uses it, then panics with that same error.
- **The value does not match**: done writes a PANIC log at that line too, then panics with an error that says what is wrong, such as `SHOULD BE NICE BUT IS ZERO`.
- Comparisons (`Same`, `Diff`, `Gt`, `HasPrefix` and the like) put the values in the message and the log. To check sensitive values, use `mustsecret` from [must](https://github.com/yylego/must), which leaves them out.

---

## Function Groups

| Group                   | Functions                      | Description                                    |
| ----------------------- | ------------------------------ | ---------------------------------------------- |
| **Errors**              | `Done`, `Must`, `Soft`         | Panic on errors, `Soft` logs a warning instead |
| **Errors Ignored**      | `Omit`, `Skip`                 | Return the value even when an error exists     |
| **Pointers**            | `Full`, `Null`                 | Check pointers are present/absent              |
| **Non-Zero Validation** | `Sure`, `Nice`, `Some`         | Validate non-zero values and return them       |
| **Non-Zero Assertion**  | `Good`, `Fine`, `Safe`         | Assert non-zero values without returning       |
| **Zero Value Checking** | `Zero`, `None`, `Void`         | Validate values are zero/absent                |
| **Value Comparisons**   | `Same`, `Diff`, `Is`, `Equals` | Compare values checking matches/differences    |

---

## Type-Specific Validation

| Type      | Purpose             | Methods                                                      |
| --------- | ------------------- | ------------------------------------------------------------ |
| **`Vce`** | Comparable values   | `Same`, `Diff`, `Is`, `Equals` - value comparison            |
| **`Vse`** | String operations   | `HasPrefix`, `HasSuffix`, `Contains` - substring checks      |
| **`Vne`** | Numeric comparisons | `Gt`, `Lt`, `Gte`, `Lte` - range validation                  |
| **`Vbe`** | Boolean assertions  | `TRUE`, `FALSE`, `YES`, `NO`, `OK` - true/false checks       |
| **`Vae`** | Slice validation    | `Sure`, `Some`, `Have`, `Length` - emptiness and size checks |
| **`Vme`** | Map validation      | `Nice`, `Some`, `Size`, `Len` - map size and content checks  |

---

## Examples

### Basic Error Handling

**Simple error check:**

```go
done.Done(run())
```

**Return value with error check:**

```go
result := done.VE(fetchData()).Done()
```

**Multiple return values** (use [rese](https://github.com/yylego/rese), which covers 0 to 9 values):

```go
v1, v2 := rese.V2(getTwoValues())
```

### Pointer Validation

**Single pointer validation:**

```go
ptr := done.VPE(getPointer()).Full()
```

**Multiple pointer validation** (use [rese](https://github.com/yylego/rese)):

```go
ptr1, ptr2 := rese.P2(getTwoPointers())
```

### Comparable Value Operations

**Check values are the same:**

```go
done.VCE(getValue()).Same(expected)
```

**Check values are different:**

```go
done.VCE(getValue()).Diff(unwanted)
```

### Numeric Comparisons

**Validate value exceeds threshold:**

```go
num := done.VNE(getNumber()).Gt(0)
```

**Less than validation:**

```go
num := done.VNE(getNumber()).Lt(100)
```

**Types based on numbers, such as `time.Duration`:**

```go
timeout := done.VNE(time.ParseDuration("30s")).Gt(0)
```

### Boolean Validation

**Ensure boolean is true:**

```go
done.VBE(checkCondition()).TRUE()
```

**Ensure boolean is false:**

```go
done.VBE(checkCondition()).FALSE()
```

### Slice Operations

**Ensure slice has elements:**

```go
items := done.VAE(getSlice()).Some()
```

**Check slice length:**

```go
done.VAE(getSlice()).Length(3)
```

### Map Operations

**Ensure map has content:**

```go
data := done.VME(getMap()).Nice()
```

**Check map size:**

```go
done.VME(getMap()).Size(5)
```

---

## Conclusion

The **Done** package brings a robust approach to error handling in Go. Through eliminating repetitive error checks, it lets you write clean, maintainable code. When building prototypes and production systems, Done helps you focus on what matters: the business logic.

**Test it out and let us know what you think!**

---

## Related Projects

Explore more error handling packages in this ecosystem:

### Advanced Packages

- **[must](https://github.com/yylego/must)** - Must-style assertions with rich type support and detailed error context
- **[rese](https://github.com/yylego/rese)** - Result extraction with panic, focused on safe value unwrapping

### Foundation Packages

- **[done](https://github.com/yylego/done)** - Simple, focused error handling (this project)
- **[sure](https://github.com/yylego/sure)** - Generates code that creates custom validation methods

Each package targets different use cases, from quick prototyping to production systems with comprehensive error handling.

---

<!-- TEMPLATE (EN) BEGIN: STANDARD PROJECT FOOTER -->
<!-- VERSION 2025-11-25 03:52:28.131064 +0000 UTC -->

## 📄 License

MIT License - see [LICENSE](LICENSE).

---

## 💬 Contact & Feedback

Contributions are welcome! Report bugs, suggest features, and contribute code:

- 🐛 **Mistake reports?** Open an issue on GitHub with reproduction steps
- 💡 **Fresh ideas?** Create an issue to discuss
- 📖 **Documentation confusing?** Report it so we can improve
- 🚀 **Need new features?** Share the use cases to help us understand requirements
- ⚡ **Performance issue?** Help us optimize through reporting slow operations
- 🔧 **Configuration problem?** Ask questions about complex setups
- 📢 **Follow project progress?** Watch the repo to get new releases and features
- 🌟 **Success stories?** Share how this package improved the workflow
- 💬 **Feedback?** We welcome suggestions and comments

---

## 🔧 Development

New code contributions, follow this process:

1. **Fork**: Fork the repo on GitHub (using the webpage UI).
2. **Clone**: Clone the forked project (`git clone https://github.com/yourname/repo-name.git`).
3. **Navigate**: Navigate to the cloned project (`cd repo-name`)
4. **Branch**: Create a feature branch (`git checkout -b feature/xxx`).
5. **Code**: Implement the changes, with tests on the main use cases
6. **Testing**: (Golang project) Ensure tests pass (`go test ./...`) and follow Go code style conventions
7. **Documentation**: Update documentation to support client-facing changes
8. **Stage**: Stage changes (`git add .`)
9. **Commit**: Commit changes (`git commit -m "Add feature xxx"`)
10. **Push**: Push to the branch (`git push origin feature/xxx`).
11. **PR**: Open a merge request on GitHub (on the GitHub webpage) with detailed description.

Please ensure tests pass and include relevant documentation updates.

---

## 🌟 Support

Welcome to contribute to this project via submitting merge requests and reporting issues.

**Project Support:**

- ⭐ **Give GitHub stars** if this project helps you
- 🤝 **Share with teammates** and (golang) programming friends
- 📝 **Write tech blogs** about development tools and workflows - we provide content writing support
- 🌟 **Join the ecosystem** - committed to supporting open source and the (golang) development scene

**Have Fun Coding with this package!** 🎉🎉🎉

<!-- TEMPLATE (EN) CLOSE: STANDARD PROJECT FOOTER -->
