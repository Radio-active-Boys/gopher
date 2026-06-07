# 📘 Chapter: Organizing Code with Files and Packages in Go

---

## 🧭 Overview

In Go, code organization is simple but powerful. Instead of manually linking files like in C/C++, Go groups related code into **packages**, and each package can span **multiple files**.

> 💡 Key idea:
> **Files are for humans. Packages are for the compiler.**

---

## 📦 1. Packages: The Core Unit

A **package** is a directory containing one or more `.go` files that all declare the same package name.

### Example Structure

```text
project/
 ├── main.go
 └── mathutils/
     ├── add.go
     ├── multiply.go
     └── helpers.go
```

Each file inside `mathutils`:

```go
package mathutils
```

---

## 🧱 2. Multiple Files, One Package

Go treats all files in the same package as if they were merged into one.

### File 1: `add.go`

```go
package mathutils

func Add(a, b int) int {
    return a + b
}
```

### File 2: `multiply.go`

```go
package mathutils

func Multiply(a, b int) int {
    return a * b
}
```

👉 Internally, Go sees:

```go
package mathutils

func Add(a, b int) int { return a + b }
func Multiply(a, b int) int { return a * b }
```

---

## 🔗 3. Importing a Package

Before importing, initialize your module:

```bash
go mod init project
```

Then import using:

```go
import "project/mathutils"
```

Use functions like:

```go
result := mathutils.Add(2, 3)
```

---

## 🔑 4. Function Visibility (Export Rules)

Go controls visibility using capitalization:

| Function Name | Accessible Outside Package |
| ------------- | -------------------------- |
| `Add`         | ✅ Yes (exported)           |
| `add`         | ❌ No (private)             |

---

## 🧠 5. Methods Belong to Types

Methods are defined on types and can live in different files.

### File: `user.go`

```go
package mathutils

type User struct {
    Name string
}
```

### File: `user_methods.go`

```go
package mathutils

func (u User) Greet() string {
    return "Hello, " + u.Name
}
```

Usage:

```go
u := mathutils.User{Name: "Go"}
message := u.Greet()
```

---

## 🧩 6. Rules for Multiple Files

✔ All files must:

* Be in the same directory
* Use the same `package` name

❌ Otherwise:

* Go treats them as different packages → compilation error

---

## 🚫 7. Common Mistakes

### ❌ Mixing package names

```go
// file1.go
package mathutils

// file2.go
package utils  // ❌ invalid in same folder
```

---

### ❌ Duplicate function names

```go
func Add() {}
func Add() {} // ❌ conflict
```

---

### ❌ Thinking files are independent

```go
// You do NOT need imports within same package
```

---

## ⚙️ 8. How Go Builds Code

When you run:

```bash
go run .
```

Go will:

1. Read `go.mod`
2. Identify packages
3. Compile each package
4. Link everything automatically

---

## 🧠 9. Mental Model

Think of a package like this:

```text
📦 mathutils
 ├── add.go
 ├── multiply.go
 └── helpers.go
```

👉 Go combines them into one logical unit:

```text
📦 ONE PACKAGE (mathutils)
```

---

## 📐 10. Organizing Large Packages

As packages grow, split files by purpose:

```text
mathutils/
 ├── add.go
 ├── multiply.go
 ├── divide.go
 ├── user.go
 └── user_methods.go
```

This improves readability, not functionality.

---

## ⚡ 11. Key Takeaways

* ✅ A package can contain many `.go` files
* ✅ All files must share the same package name
* ✅ Functions are identified by `package.function`
* ✅ Methods attach to types, not files
* ❌ File names do not affect program logic

---

## 🧪 12. Practice Task

Try creating:

* A package named `geometry`
* One file for area calculations
* One file for perimeter calculations
* One file for shape types

Then import and use it in a main program.

---

## 🚀 Next Steps

To deepen your understanding, explore:

* Interfaces across packages
* Dependency management (`go mod tidy`)
* Testing in multiple files (`*_test.go`)
* Real-world project structure

---

> 📌 Final Insight:
> In Go, **structure your thinking around packages—not files.**
