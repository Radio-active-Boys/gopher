# 📘 Go Notes Book — Packages, Modules, and Best Practices

---

# 🧭 Chapter 1: Foundations of Go Code Organization

---

## 📦 What is a Package?

A **package** is a directory containing `.go` files that share the same package name.

```go
package mathutils
```

> 📌 A package is the fundamental unit of code organization in Go.

---

## 🧱 Multiple Files in One Package

A package can contain many files:

```text
mathutils/
 ├── add.go
 ├── multiply.go
 └── helper.go
```

All files:

```go
package mathutils
```

---

### 🧠 Concept

> All files inside a package are treated as one combined program.

---

### Example

```go
// add.go
func Add(a, b int) int {
    return a + b
}
```

```go
// multiply.go
func Multiply(a, b int) int {
    return a * b
}
```

---

## 🔗 Importing a Package

```go
import "project/mathutils"
```

Usage:

```go
result := mathutils.Add(2, 3)
```

---

# 🧭 Chapter 2: Modules and `go.mod`

---

## 📄 What is a Module?

A **module** is the root of a Go project.

---

## ⚙️ Initialize Module

```bash
go mod init project
```

---

## 📄 Example `go.mod`

```go
module project

go 1.22
```

---

## 🔑 Rule

> Import path = module name + folder

```go
import "project/mathutils"
```

---

## ✏️ Customizing Module Name

```go
module myapp
```

or

```go
module github.com/user/project
```

---

## ⚠️ Note

> Changing module name requires updating all imports.

---

# 🧭 Chapter 3: File vs Package Concept

---

## 🧠 Core Idea

> Files are for organization. Packages define behavior.

---

## ❌ Not Allowed

```bash
go build main.go helper.go
```

---

## ✅ Correct Way

```bash
go run .
```

---

## ⚙️ Build Process

1. Read `go.mod`
2. Identify packages
3. Compile packages
4. Link automatically

---

# 🧭 Chapter 4: Exported vs Unexported

---

## 🔐 Rule

| Name  | Visibility |
| ----- | ---------- |
| `Add` | Public     |
| `add` | Private    |

---

## Example

```go
package mathutils

func Add(a, b int) int {
    return a + b
}
```

---

## Usage

```go
mathutils.Add(2, 3)
```

---

# 🧭 Chapter 5: Methods and Types

---

## 📌 Definition

Methods belong to **types**, not files.

---

### Example

```go
// user.go
package user

type User struct {
    Name string
}
```

```go
// user_methods.go
package user

func (u User) Greet() string {
    return "Hello " + u.Name
}
```

---

### Usage

```go
u := user.User{Name: "Go"}
u.Greet()
```

---

# 🧭 Chapter 6: Nested Folders and Packages

---

## 📌 Core Rule

> Each folder = one package

---

## 📁 Example

```text
gopher/
 └── ch1/
      ├── ony.go        → package ch1
      └── users/
           └── user.go  → package users
```

---

## 🧠 Key Insight

> Nested folders create separate packages, not sub-packages.

---

## 🔗 Import Paths

| Folder      | Package | Import Path        |
| ----------- | ------- | ------------------ |
| `ch1`       | ch1     | `gopher/ch1`       |
| `ch1/users` | users   | `gopher/ch1/users` |

---

## 📌 Usage

```go
import (
    "gopher/ch1"
    "gopher/ch1/users"
)
```

---

# 🧭 Chapter 7: Package Interaction

---

## Example

```go
// ch1
func Hello() string {
    return "Hello"
}
```

```go
// users
func UserHandler() string {
    return "User"
}
```

---

```go
fmt.Println(ch1.Hello())
fmt.Println(users.UserHandler())
```

---

# 🧭 Chapter 8: Naming Conventions

---

## 📌 Variables

```go
count := 10
totalUsers := 50
```

---

## 📌 Functions

```go
func Add(a, b int) int
func calculateTotal() int
```

---

## 📌 Packages

```text
mathutils
userauth
```

Rules:

* lowercase only
* no underscores
* short names

---

## 📌 Files

```text
user.go
user_service.go
math.go
```

---

# 🧭 Chapter 9: Project Structure

---

## 🧪 Small Project

```text
project/
 ├── go.mod
 ├── main.go
 └── utils/
```

---

## 🏗 Medium Project

```text
project/
 ├── internal/
 ├── pkg/
 ├── api/
 └── go.mod
```

---

## 🏢 Large Project

```text
project/
 ├── cmd/
 ├── internal/
 ├── pkg/
 ├── configs/
 └── go.mod
```

---

# 🧭 Chapter 10: Package Design

---

## 📌 Principles

* One package = one responsibility
* Keep packages small
* Avoid dumping everything in one package

---

## Example

```text
user/
math/
auth/
```

---

# 🧭 Chapter 11: Function Design

---

## ✔ Good

```go
func Add(a, b int) int {
    return a + b
}
```

---

## ❌ Avoid

```go
func DoEverything() {
    // very large function
}
```

---

# 🧭 Chapter 12: Error Handling

---

## ✔ Proper Handling

```go
result, err := doSomething()
if err != nil {
    return err
}
```

---

# 🧭 Chapter 13: Formatting

---

## Use formatter

```bash
go fmt ./...
```

---

# 🧭 Chapter 14: Writing Style

---

## 📌 Principle

> Clarity > cleverness

---

## ✔ Simple

```go
if ready {
    start()
}
```

---

# 🧭 Chapter 15: Mental Model

---

```text
Module → Project root
Package → Logical unit
File → Organization only
```

---

# ⚡ Final Summary

---

* Packages organize code
* Modules define project identity
* Files are only for structure
* Imports connect packages
* Capital letters control visibility

---

# 🏁 Final Insight

> Write Go code that is simple, readable, and predictable.

---
