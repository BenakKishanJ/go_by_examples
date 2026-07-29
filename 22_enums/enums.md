# Go Enums Explained

Go does **not** have a built-in `enum` keyword like Java, C#, or Rust.

Instead, Go uses:

- A custom type
- Constants
- `iota`
- Methods

to create something that behaves like an enum.

We'll use this program as our reference.

---

# The Complete Program

```go
package main

import "fmt"

type ServerState int

const (
	StateIdle ServerState = iota
	StateConnected
	StateError
	StateRetrying
)

var stateName = map[ServerState]string{
	StateIdle:      "idle",
	StateConnected: "connected",
	StateError:     "error",
	StateRetrying:  "retrying",
}

func (ss ServerState) String() string {
	return stateName[ss]
}

func main() {
	ns := transition(StateIdle)
	fmt.Println(ns)

	ns2 := transition(ns)
	fmt.Println(ns2)
}

func transition(s ServerState) ServerState {
	switch s {
	case StateIdle:
		return StateConnected
	case StateConnected, StateRetrying:
		return StateIdle
	case StateError:
		return StateError
	default:
		panic(fmt.Errorf("unknown state: %s", s))
	}
}
```

---

# 1. Creating a New Type

```go
type ServerState int
```

This creates a **new type** named `ServerState` whose underlying type is `int`.

Think of it like this:

```
int
 └── ServerState
```

Although it stores integers internally, `ServerState` is its **own type**.

For example:

```go
var x int = 1
var y ServerState = 1
```

Both contain the value `1`, but they are **different types**.

This is why the following doesn't compile:

```go
transition(1)
```

because `1` is an `int`, while the function expects a `ServerState`.

You must explicitly convert:

```go
transition(ServerState(1))
```

This gives us compile-time type safety.

---

# 2. Creating Enum Values

```go
const (
	StateIdle ServerState = iota
	StateConnected
	StateError
	StateRetrying
)
```

This defines the possible values of our enum.

It is equivalent to writing:

```go
const (
	StateIdle      ServerState = 0
	StateConnected ServerState = 1
	StateError     ServerState = 2
	StateRetrying  ServerState = 3
)
```

Go simply saves us from writing all those numbers.

---

# 3. Understanding `iota`

Inside every `const (...)` block, `iota` starts at **0** and increases by **1** on every new line.

Example:

```go
const (
	A = iota
	B
	C
	D
)
```

becomes

```
A = 0
B = 1
C = 2
D = 3
```

Every constant block starts counting from zero again.

Example:

```go
const (
	X = iota
	Y
)

const (
	A = iota
	B
)
```

Results:

```
X = 0
Y = 1

A = 0
B = 1
```

---

# 4. Why Don't We Repeat the Type?

Only the first line specifies the type:

```go
StateIdle ServerState = iota
```

The remaining lines omit everything:

```go
StateConnected
StateError
StateRetrying
```

This works because Go copies the previous expression.

The compiler behaves as if you had written:

```go
StateIdle      ServerState = iota
StateConnected ServerState = iota
StateError     ServerState = iota
StateRetrying  ServerState = iota
```

Then `iota` is evaluated separately on each line.

Result:

```
StateIdle      = 0
StateConnected = 1
StateError     = 2
StateRetrying  = 3
```

---

# 5. The Actual Values

Internally, these constants are simply integers.

| Name           | Value |
| -------------- | ----: |
| StateIdle      |     0 |
| StateConnected |     1 |
| StateError     |     2 |
| StateRetrying  |     3 |

The important difference is their type.

Instead of being plain integers, they are of type:

```go
ServerState
```

---

# 6. Printing Enum Values

Without any additional code:

```go
fmt.Println(StateError)
```

would print

```
2
```

which isn't very user-friendly.

We would rather see

```
error
```

---

# 7. Creating a Lookup Table

```go
var stateName = map[ServerState]string{
	StateIdle:      "idle",
	StateConnected: "connected",
	StateError:     "error",
	StateRetrying:  "retrying",
}
```

This is simply a map.

Think of it as:

```
0 → "idle"
1 → "connected"
2 → "error"
3 → "retrying"
```

Whenever we know the enum value, we can easily obtain its name.

---

# 8. The `String()` Method

```go
func (ss ServerState) String() string {
	return stateName[ss]
}
```

The unusual part is

```go
(ss ServerState)
```

This is called a **method receiver**.

It means:

> "Attach this function to the `ServerState` type."

Instead of writing

```go
String(state)
```

we can now write

```go
state.String()
```

Inside the method,

```go
ss
```

is simply the current value.

Example:

```go
state := StateError
fmt.Println(state.String())
```

Inside the method,

```
ss == StateError
```

so the function returns

```go
stateName[StateError]
```

which is

```
"error"
```

---

# 9. Why Does `fmt.Println()` Automatically Use `String()`?

The `fmt` package checks whether a value has a method with this signature:

```go
String() string
```

If it exists, Go automatically calls it.

Therefore,

```go
fmt.Println(StateError)
```

behaves like

```go
fmt.Println(StateError.String())
```

Output:

```
error
```

instead of

```
2
```

This works because `ServerState` implements the `fmt.Stringer` interface.

---

# 10. The Transition Function

```go
func transition(s ServerState) ServerState
```

This function accepts one server state and returns the next state.

The logic is implemented using a switch.

```go
switch s {
case StateIdle:
	return StateConnected

case StateConnected, StateRetrying:
	return StateIdle

case StateError:
	return StateError

default:
	panic(...)
}
```

Visualized:

```
Idle
 │
 ▼
Connected
 │
 ▼
Idle


Retrying
 │
 ▼
Idle


Error
 │
 ▼
Error
```

This is a simple state machine.

---

# 11. Walking Through `main()`

## First call

```go
ns := transition(StateIdle)
```

Input:

```
StateIdle
```

The function returns

```
StateConnected
```

Printing:

```go
fmt.Println(ns)
```

calls

```go
ns.String()
```

which prints

```
connected
```

---

## Second call

```go
ns2 := transition(ns)
```

Since

```
ns == StateConnected
```

the function returns

```
StateIdle
```

Printing gives

```
idle
```

---

# Final Output

```
connected
idle
```

---

# Summary

Go enums are built from four simple features.

## 1. Custom Type

```go
type ServerState int
```

Creates a new type.

---

## 2. Constants

```go
const (
	StateIdle ServerState = iota
	StateConnected
	StateError
	StateRetrying
)
```

Defines all valid values.

---

## 3. `iota`

Automatically generates consecutive numbers.

```
0
1
2
3
```

---

## 4. Methods

```go
func (ss ServerState) String() string
```

Attaches behavior to the enum so it prints readable names.

---

# Mental Model

Whenever you see this:

```go
type Color int

const (
	Red Color = iota
	Green
	Blue
)
```

Mentally translate it to:

```go
type Color int

const (
	Red   Color = 0
	Green Color = 1
	Blue  Color = 2
)
```

That's almost everything happening.

The rest of the code (maps, methods, and `fmt.Stringer`) simply makes those integer values easier to work with and print.
