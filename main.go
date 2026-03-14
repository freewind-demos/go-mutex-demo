package main

import (
	"fmt"
	"sync"
	"time"
)

// 演示 Go 语言的 sync.Mutex（互斥锁）

// 账户结构体
type Account struct {
	balance int
	mu      sync.Mutex // 互斥锁
}

// 存款
func (a *Account) Deposit(amount int) {
	a.mu.Lock()         // 加锁
	defer a.mu.Unlock() // 解锁
	a.balance += amount
}

// 取款
func (a *Account) Withdraw(amount int) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.balance >= amount {
		a.balance -= amount
		return true
	}
	return false
}

// 查询余额
func (a *Account) Balance() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.balance
}

// 使用 RWMutex（读写锁）
type SafeMap struct {
	mu   sync.RWMutex
	data map[string]int
}

func NewSafeMap() *SafeMap {
	return &SafeMap{data: make(map[string]int)}
}

func (m *SafeMap) Set(key string, value int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data[key] = value
}

func (m *SafeMap) Get(key string) int {
	m.mu.RLock()         // 读锁
	defer m.mu.RUnlock() // 解锁
	return m.data[key]
}

func (m *SafeMap) GetAll() map[string]int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make(map[string]int)
	for k, v := range m.data {
		result[k] = v
	}
	return result
}

func main() {
	// ========== 基本互斥锁 ==========
	account := &Account{balance: 1000}

	// 多个 goroutine 同时操作
	for i := 0; i < 5; i++ {
		go func() {
			account.Deposit(100)
		}()
		go func() {
			account.Withdraw(50)
		}()
	}

	time.Sleep(200 * time.Millisecond)
	fmt.Printf("最终余额: %d\n", account.Balance())

	// ========== 读写锁示例 ==========
	safeMap := NewSafeMap()

	// 多个读操作（可以并发）
	for i := 0; i < 3; i++ {
		go func(id int) {
			for j := 0; j < 5; j++ {
				val := safeMap.Get("key")
				fmt.Printf("Reader %d: key=%s, value=%d\n", id, "key", val)
				time.Sleep(10 * time.Millisecond)
			}
		}(i)
	}

	// 写操作
	go func() {
		for i := 0; i < 3; i++ {
			safeMap.Set("key", i)
			fmt.Printf("Writer: 设置 key=%d\n", i)
			time.Sleep(50 * time.Millisecond)
		}
	}()

	time.Sleep(300 * time.Millisecond)
	fmt.Printf("最终数据: %v\n", safeMap.GetAll())
}
