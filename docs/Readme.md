# 📘 Chapter 1: Go Packages, Modules, and File Organization (Complete Guide)

---

## 🧭 1. Introduction

Go organizes code very differently from languages like C/C++.

> ❗ You do NOT manually link files
> ✅ You organize code using **packages and modules**

This chapter covers everything you need to understand:

* How Go links files
* How packages work across multiple files
* How `go.mod` defines your project
* Why your earlier errors happened
* How to fix and structure real projects

---

## 📦 2. Packages: The Core Building Block

A **package** is a folder containing `.go` files with the same package name.

---

### 📁 Example

```text
project/
 └── ch1/
     ├── file1.go
     ├── file2.go
     └── file3.go
```

Each file:

```go
package ch1
```

---

### 🧠 Key Idea

> All files in a package are treated as **one combined unit**

---

### ✔ Equivalent View

```go
// file1.go
func A() {}

// file2.go
func B() {}
```

👉 Go sees:

```go
func A() {}
func B() {}
```

---

## 🔢 3. How Many Files Can a Package Have?

> ✅ Unlimited (practically)

* 1 file → OK
* 50 files → OK
* 500 files → still OK

👉 Files are just for **organization**, not separation

---

## 🔗 4. How Go Links Code

Go uses **imports**, not file linking.

---

### ❌ Wrong (C-style thinking)

```bash
go build main.go helper.go
```

👉 Error:

```
named files must all be in one directory
```

---

### ✅ Correct (Go way)

```bash
go run .
```

👉 Go:

1. Finds packages
2. Compiles them
3. Links automatically

---

## 🧱 5. Modules and `go.mod`

A **module** is your project root.

---

### Initialize

```bash
go mod init gopher
```

---

### `go.mod`

```go
module gopher

go 1.22
```

---

### 🧠 Key Rule

> Import path = **module name + folder**

---

### Example

```go
import "gopher/ch1"
```

---

## ✏️ 6. Customizing `go.mod`

You can edit:

```go
module gopher
```

To:

```go
module myapp
```

OR:

```go
module github.com/user/project
```

---

### ⚠️ Important

If you change module name:

👉 You MUST update all imports

---

## 🔐 7. Exported vs Unexported (Critical Rule)

Go uses **capitalization** instead of keywords.

---

### Table

| Name     | Visibility |
| -------- | ---------- |
| `OnySum` | ✅ Public   |
| `onySum` | ❌ Private  |

---

### Example

```go
package ch1

func OnySum(a int, b int) int {
    return a + b
}
```

---

### Usage

```go
import "gopher/ch1"

ch1.OnySum(2, 3) // ✅ works
```

---

### ❌ This fails

```go
ch1.onySum(2, 3)
```

---

## 🧠 8. Methods and Types Across Files

Methods belong to **types**, not files.

---

### File: `user.go`

```go
package ch1

type User struct {
    Name string
}
```

---

### File: `user_methods.go`

```go
package ch1

func (u User) Greet() string {
    return "Hello " + u.Name
}
```

---

### Usage

```go
u := ch1.User{Name: "Go"}
u.Greet()
```

---

## 🧩 9. Rules for Multi-file Packages

✔ All files must:

* Be in same folder
* Use same package name

❌ Otherwise:

* Compile error

---

## 🚫 10. Common Errors (Explained)

---

### ❌ Error 1: "not in std"

```go
import "ch1/ony"
```

👉 Go thinks it’s a standard library

✔ Fix:

```go
import "gopher/ch1"
```

---

### ❌ Error 2: Multiple directories build

```bash
go build hello.go ch1/ony.go
```

👉 Not allowed

✔ Fix:

```bash
go run .
```

---

### ❌ Error 3: Unexported function

```go
ch1.onySum()
```

👉 Not accessible

✔ Fix:

```go
ch1.OnySum()
```

---

## ⚙️ 11. Internal vs External Access

---

### Same package

```go
func A() {
    B() // ✅ works
}
```

---

### Different package

```go
ch1.B() // only if B is exported
```

---

## 🧠 12. Mental Model

```text
Module (gopher)
│
├── Package main
│
└── Package ch1
     ├── file1.go
     ├── file2.go
```

---

👉 Think:

* 📦 Package = logic unit
* 📄 File = organization
* 🧾 Module = project identity

---

## 🧪 13. Example Project

---

### Structure

```text
gopher/
 ├── go.mod
 ├── main.go
 └── ch1/
     └── calc.go
```

---

### `ch1/calc.go`

```go
package ch1

func Add(a, b int) int {
    return a + b
}
```

---

### `main.go`

```go
package main

import (
    "fmt"
    "gopher/ch1"
)

func main() {
    fmt.Println(ch1.Add(2, 3))
}
```

---

## ⚡ 14. Best Practices

* ✅ Use meaningful module names
* ✅ Keep packages small and focused
* ✅ Split files by purpose
* ✅ Export only what is needed
* ❌ Don’t think in terms of file linking

---

## 🧠 15. Final Summary

> 📌 In Go:
>
> * You don’t link files → you import packages
> * Multiple files = one package
> * Module name defines imports
> * Capitalization controls visibility

---

## 🚀 Final Insight

> Go is designed to be simple:
>
> **Organize by packages, not by files.**
>
> Once you understand this, most beginner errors disappear.

---

# 📘 Chapter 2: Go Best Practices — Naming, Structure, and Writing Style

---

## 🧭 1. Why Best Practices Matter

Go is designed for **readability and simplicity**.
Good Go code should feel:

* Easy to read 👀
* Easy to maintain 🔧
* Predictable for others 🤝

> 📌 In Go, **clarity > cleverness**

---

## ✍️ 2. Naming Conventions

---

### 🔤 General Rules

* Use **short, meaningful names**
* Avoid unnecessary abbreviations
* Be consistent

---

### 📌 Variables

```go
count := 10      // ✅ good
c := 10          // ⚠ only for short scopes
totalUsers := 50 // ✅ clear
```

---

### 📌 Functions

```go
func Add(a, b int) int        // ✅ exported
func calculateTotal() int     // ✅ internal
```

---

### 📌 Packages

```text
mathutils   ✅
userauth    ✅
MyPackage   ❌ (no uppercase)
```

👉 Rules:

* Always lowercase
* No underscores
* Keep it short

---

### 📌 Files

```text
user.go
user_service.go
math.go
```

👉 Use:

* lowercase
* underscores only if needed

---

## 🔐 3. Export Rules (Very Important)

| Name  | Meaning            |
| ----- | ------------------ |
| `Add` | Public (exported)  |
| `add` | Private (internal) |

---

### ✔ Example

```go
func Add(a, b int) int   // usable outside
func helper() {}         // internal only
```

---

## 🧱 4. Project Structure (Recommended)

---

### 🧪 Small Project

```text
project/
 ├── go.mod
 ├── main.go
 └── utils/
     └── helper.go
```

---

### 🏗 Medium Project

```text
project/
 ├── go.mod
 ├── main.go
 ├── internal/
 │    └── logic/
 ├── pkg/
 │    └── utils/
 └── api/
```

---

### 🏢 Real-World Style

```text
project/
 ├── cmd/        → entry points
 ├── internal/   → private code
 ├── pkg/        → reusable code
 ├── api/        → handlers / routes
 ├── configs/    → config files
 └── go.mod
```

---

## 📦 5. Package Design Principles

---

### ✔ Keep packages focused

```text
user/      → user logic
math/      → math functions
```

❌ Avoid:

```text
utils/ → everything dumped here
```

---

### ✔ One responsibility per package

> A package should do **one thing well**

---

## 🧩 6. File Organization Inside Package

Split by purpose:

```text
user/
 ├── user.go          → struct
 ├── user_service.go  → logic
 ├── user_repo.go     → database
```

---

## 🧠 7. Function Design

---

### ✔ Keep functions small

```go
func Add(a, b int) int {
    return a + b
}
```

---

### ❌ Avoid large functions

```go
func DoEverything() {
    // 200 lines ❌
}
```

---

## 🎯 8. Error Handling Style

---

### ✔ Always handle errors

```go
result, err := doSomething()
if err != nil {
    return err
}
```

---

### ❌ Never ignore errors

```go
result, _ := doSomething() // ❌ bad practice
```

---

## 📏 9. Formatting Rules

---

### ✔ Use Go formatter

```bash
go fmt ./...
```

👉 Go enforces:

* indentation
* spacing
* alignment

---

### ✔ Example

```go
if x > 10 {
    fmt.Println("big")
}
```

---

## 🧠 10. Writing Style Philosophy

---

### ✔ Be simple

```go
if ready {
    start()
}
```

---

### ❌ Avoid clever tricks

```go
startIfReady := func() { if ready { start() } } // ❌ unnecessary
```

---

## 🔄 11. Dependency Management

---

### ✔ Keep `go.mod` clean

```bash
go mod tidy
```

---

### ✔ Use clear module names

```go
module github.com/username/project
```

---

## 🚫 12. Common Anti-Patterns

---

### ❌ God package

```text
utils/
 ├── everything.go
```

---

### ❌ Long names

```go
CalculateTotalNumberOfUsersInDatabase() ❌
```

---

### ❌ Over-structuring too early

```text
project/
 ├── 20 folders for small app ❌
```

---

## 🧠 13. Mental Model

```text
Good Go code =
simple + readable + predictable
```

---

## ⚡ 14. Quick Checklist

Before writing code:

* ✅ Is the name clear?
* ✅ Is the function small?
* ✅ Is the package focused?
* ✅ Is it readable?
* ✅ Are exports correct?

---

## 🏁 Final Insight

> 📌 Write Go code for humans first, compiler second.

---

## 🚀 What Next?

You’re now ready for:

* 📘 Interfaces (core Go concept)
* 📘 Struct design patterns
* 📘 Concurrency (goroutines, channels)
* 📘 Building real-world projects

---
