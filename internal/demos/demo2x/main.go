package main

import (
	"errors"
	"fmt"

	"github.com/yylego/done"
)

func main() {
	// Classic approach: check results with explicit validation
	// 经典方式：使用显式验证检查结果
	WithClassicErrorHandling()

	// Compact approach: use done.VPE(...).Full() to reduce boilerplate
	// 紧凑方式：使用 done.VPE(...).Full() 减少样板代码
	WithCompactErrorHandling()
}

// WithClassicErrorHandling demonstrates classic validation with explicit checks.
// Pros: Explicit and distinct; Cons: Verbose code.
// WithClassicErrorHandling 展示经典的显式检查验证。
// 优点：显式且清晰；缺点：代码冗长。
func WithClassicErrorHandling() {
	account, err := fetchAccount()
	if err != nil {
		panic(err) // Check each step // 检查每个步骤
	}
	if account == nil {
		panic(errors.New("account is nil")) // Validate account exists // 验证账户存在
	}
	config, err := fetchConfig()
	if err != nil {
		panic(err) // Check each step // 检查每个步骤
	}
	if config == nil {
		panic(errors.New("config is nil")) // Validate config exists // 验证配置存在
	}
	fmt.Println(account, config) // Print both account and config // 打印账户和配置
}

// WithCompactErrorHandling uses done.VPE(...).Full() to shorten validation.
// Pros: Concise code; Cons: Validation is implicit.
// WithCompactErrorHandling 使用 done.VPE(...).Full() 简化验证。
// 优点：代码简洁；缺点：验证是隐式的。
func WithCompactErrorHandling() {
	account := done.VPE(fetchAccount()).Full() // Checks the error, and that the result is not nil // 检查错误和指针
	config := done.VPE(fetchConfig()).Full()   // Checks the error, and that the result is not nil // 检查错误和指针
	fmt.Println(account, config)               // Print both account and config // 打印账户和配置
}

// ----------------------------------------------------------------------
// Simulated business logic with demonstration data.
// 以下部分仅为演示用途，模拟业务逻辑。
// ----------------------------------------------------------------------

// Account represents an account in the system.
// Account 表示系统中的账户。
type Account struct {
	ID   int    // Account ID // 账户ID
	Name string // Account name // 账户名称
}

// Config represents configuration settings.
// Config 表示配置设置。
type Config struct {
	Timeout int // Timeout in seconds // 超时时间（秒）
	Retries int // Retries on failure // 失败重试次数
}

// fetchAccount simulates fetching account data.
// fetchAccount 模拟获取账户数据。
func fetchAccount() (*Account, error) {
	return &Account{
		ID:   1,
		Name: "Alice",
	}, nil
}

// fetchConfig simulates fetching config data.
// fetchConfig 模拟获取配置数据。
func fetchConfig() (*Config, error) {
	return &Config{
		Timeout: 30,
		Retries: 3,
	}, nil
}
