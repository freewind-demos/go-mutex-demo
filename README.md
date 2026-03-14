# Go Mutex Demo

## 简介

演示 Go 语言中的互斥锁（Mutex）和读写锁（RWMutex）的使用。

## 基本原理

Mutex 提供独占访问，RWMutex 允许并发读但独占写。适合保护共享资源。

## 启动和使用

### 环境要求
- Go 1.21+

### 安装和运行

```bash
cd go-mutex-demo
go run main.go
```

## 教程

### 互斥锁

```go
type Account struct {
    balance int
    mu      sync.Mutex
}

func (a *Account) Deposit(amount int) {
    a.mu.Lock()
    defer a.mu.Unlock()
    a.balance += amount
}
```

### 读写锁

```go
type SafeMap struct {
    mu   sync.RWMutex
    data map[string]int
}

func (m *SafeMap) Get(key string) int {
    m.mu.RLock()
    defer m.mu.RUnlock()
    return m.data[key]
}

func (m *SafeMap) Set(key string, value int) {
    mu.Lock()
    defer mu.Unlock()
    m.data[key] = value
}
```

### 要点

1. Lock/Unlock 必须配对
2. defer 确保锁释放
3. 读多写少用 RWMutex
4. 避免死锁
