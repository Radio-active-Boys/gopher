# 📘 Chapter: Go Project Structure (Beginner → Professional)

---

## 🧭 1. Introduction

A well-structured Go project makes your code:

* Easy to read 👀
* Easy to scale 📈
* Easy to maintain 🔧

> 📌 In Go, structure is simple but intentional.

---

## 📦 2. Basic Project Structure (Beginner Level)

For small projects, a simple layout is enough:

```text id="3q9q3y"
project/
│── go.mod
│── main.go
│
├── users/
│   └── user.go
│
├── core/
│   └── core.go
```

---

### 🧠 Explanation

* `go.mod` → defines module
* `main.go` → entry point
* `users/` → user-related logic
* `core/` → main logic

---

## 🔑 3. Key Principle

> 📌 Organize by **responsibility**, not by file type or chapters

---

## 🧱 4. Intermediate Structure

As your project grows:

```text id="m0v8d2"
project/
│── go.mod
│── README.md
│
├── cmd/
│   └── app/
│       └── main.go
│
├── internal/
│   ├── users/
│   │   └── user.go
│   └── core/
│       └── core.go
│
├── docs/
│   └── notes.md
```

---

## 📁 5. Folder Breakdown

---

### 📌 `cmd/`

```text id="fq3c67"
cmd/app/main.go
```

* Entry point of application
* Each folder = one executable

---

### 📌 `internal/`

```text id="gm0tnk"
internal/users/
internal/core/
```

* Private application logic
* Cannot be imported outside the module

---

### 📌 `docs/`

```text id="u2p0b5"
docs/
```

* Notes, documentation, learning material

---

### 📌 `README.md`

* Project overview
* Setup instructions

---

## 🧠 6. Why This Structure Works

---

### ✔ Separation of concerns

* Entry → `cmd/`
* Logic → `internal/`
* Docs → `docs/`

---

### ✔ Scalability

You can grow without breaking structure.

---

### ✔ Readability

Anyone can quickly understand your project.

---

## 🧩 7. Naming Best Practices

---

### 📌 Folders

```text id="l7z6fi"
users        ✅
auth         ✅
mathutils    ✅
Ch1          ❌
```

---

### 📌 Files

```text id="4s6fxq"
user.go
user_service.go
auth_handler.go
```

---

### 📌 Rules

* lowercase only
* meaningful names
* no unnecessary abbreviations

---

## 🔐 8. Package Design

---

### ✔ One responsibility per package

```text id="4zok9t"
users/   → user logic
auth/    → authentication
```

---

### ❌ Avoid dumping

```text id="8f2kvy"
utils/ → everything ❌
```

---

## ⚙️ 9. Entry Point Example

---

### `cmd/app/main.go`

```go id="mhl9r9"
package main

import (
    "fmt"
    "project/internal/users"
)

func main() {
    fmt.Println(users.GetUser())
}
```

---

### `internal/users/user.go`

```go id="r71d2s"
package users

func GetUser() string {
    return "User data"
}
```

---

## 🧠 10. Mental Model

```text id="qzsd5s"
cmd/        → runs the program
internal/   → contains logic
docs/       → contains notes
```

---

## 🚫 11. Common Structuring Mistakes

---

### ❌ Naming by chapters

```text id="7rjvrc"
ch1/
ch2/
```

---

### ❌ Random folders

```text id="kmc5c9"
misc/
temp/
stuff/
```

---

### ❌ Deep nesting

```text id="vkl7ru"
a/b/c/d/e ❌
```

---

## ⚡ 12. Minimal vs Professional

---

### ✔ Minimal

```text id="2p5b1u"
project/
│── go.mod
│── main.go
│── users/
```

---

### ✔ Professional

```text id="1b7wd5"
project/
│── go.mod
│── README.md
│
├── cmd/
├── internal/
├── docs/
```

---

## 🏁 13. Final Summary

---

* Use `cmd/` for entry points
* Use `internal/` for logic
* Use `docs/` for notes
* Name packages by purpose
* Keep structure simple and scalable

---

## 🚀 Final Insight

> 📌 Good structure makes your code future-proof.

---
