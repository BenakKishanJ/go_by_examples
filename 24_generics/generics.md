# Go Generics Explained

Starting with **Go 1.18**, the language introduced **generics** (also called **type parameters**).

Before generics, if you wanted a function that worked with different types, you had to either:

- Write multiple versions of the same function.
- Use `interface{}` (now `any`), losing type safety.

Generics solve this by allowing you to write code **once** and use it with many types while keeping compile-time type safety.

We'll explain generics using this program.

---

# The Complete Program

```go
package main

import "fmt"

func SlicesIndex[S ~[]E, E comparable](s S, v E) int {
	for i := range s {
		if v == s[i] {
			return i
		}
	}
	return -1
}

type List[T any] struct {
	head, tail *element[T]
}

type element[T any] struct {
	next *element[T]
	val  T
}

func (lst *List[T]) Push(v T) {
	if lst.tail == nil {
		lst.head = &element[T]{val: v}
		lst.tail = lst.head
	} else {
		lst.tail.next = &element[T]{val: v}
		lst.tail = lst.tail.next
	}
}

func (lst *List[T]) AllElements() []T {
	var elems []T
	for e := lst.head; e != nil; e = e.next {
		elems = append(elems, e.val)
	}
	return elems
}

func main() {
	var s = []string{"foo", "bar", "zoo"}

	fmt.Println(SlicesIndex(s, "zoo"))

	lst := List[int]{}
	lst.Push(10)
	lst.Push(13)
	lst.Push(23)

	fmt.Println(lst.AllElements())
}
```

---

# Why Do We Need Generics?

Suppose you want to find an element inside a slice.

Without generics, you would write separate functions.

```go
func IndexInt(s []int, v int) int
```

```go
func IndexString(s []string, v string) int
```

```go
func IndexFloat(s []float64, v float64) int
```

Every function contains the exact same logic.

Generics let us write it only once.

---

# Generic Functions

The generic version is

```go
func SlicesIndex[S ~[]E, E comparable](s S, v E) int
```

Everything inside the square brackets is the **type parameter list**.

Think of it like function parameters, except they're **types instead of values**.

Normal function:

```go
func Add(a int, b int)
```

Parameters:

```
a
b
```

Generic function:

```go
func Example[T any](value T)
```

Type parameter:

```
T
```

---

# Understanding the Type Parameters

Let's simplify the signature.

```go
func SlicesIndex[S ~[]E, E comparable]
```

There are **two type parameters**.

```
S
E
```

---

## `E`

```go
E comparable
```

means

> "`E` can be any type that supports `==` and `!=`."

Examples:

```
int
string
bool
float64
```

All of these are comparable.

Not allowed:

```
slice
map
function
```

because Go cannot compare them with `==`.

---

## `S`

```go
S ~[]E
```

This is the part that usually confuses people.

Let's build it slowly.

First,

```go
[]E
```

means

```
a slice of E
```

Examples:

If

```
E = int
```

then

```
[]E
```

becomes

```
[]int
```

If

```
E = string
```

then

```
[]E
```

becomes

```
[]string
```

---

## What Does `~` Mean?

The `~` means

> "Any type whose underlying type is..."

Example:

```go
type Names []string
```

Even though `Names` is not literally `[]string`, its underlying type is.

Without `~`

```go
S []E
```

only accepts exactly `[]E`.

With

```go
S ~[]E
```

it also accepts

```go
type MySlice []string
```

or

```go
type Numbers []int
```

because their underlying types are slices.

You can think of

```
~[]E
```

as saying

> "A slice or any custom type built on top of a slice."

---

# Reading the Whole Signature

Now the entire signature becomes much easier to read.

```go
func SlicesIndex[S ~[]E, E comparable]
```

means

> This function works on:
>
> - any slice type `S`
> - whose elements are type `E`
> - where `E` supports `==`

---

# The Function Body

```go
for i := range s {
	if v == s[i] {
		return i
	}
}
```

Nothing about the implementation is generic anymore.

After the compiler determines the actual types,

it behaves exactly like

```go
func IndexString(...)
```

or

```go
func IndexInt(...)
```

---

# Calling Generic Functions

## Type Inference

```go
SlicesIndex(s, "zoo")
```

The compiler sees

```go
s
```

is

```go
[]string
```

Therefore

```
S = []string
```

It also sees

```go
"zoo"
```

is

```
string
```

Therefore

```
E = string
```

The compiler automatically transforms the call into

```go
SlicesIndex[[]string, string](s, "zoo")
```

You almost never need to write the type arguments yourself.

---

## Explicit Type Arguments

You can also write

```go
SlicesIndex[[]string, string](s, "zoo")
```

This means

```
S = []string

E = string
```

This is identical to the inferred version.

---

# Generic Types

Generics aren't only for functions.

You can also make entire types generic.

Example:

```go
type List[T any] struct {
	head, tail *element[T]
}
```

Instead of storing only one type,

```
List
```

can now store

```
int
string
bool
Person
Book
Animal
```

or any other type.

---

# What Does `T any` Mean?

```go
T any
```

means

> "`T` can be any type."

`any` is simply an alias for

```go
interface{}
```

Examples:

```
List[int]

List[string]

List[Person]

List[float64]
```

All are valid.

---

# Generic Struct Fields

```go
head, tail *element[T]
```

Notice the `[T]`.

The `element` struct is also generic.

```go
type element[T any] struct {
	next *element[T]
	val T
}
```

If

```go
List[int]
```

then

```
T = int
```

So the compiler sees

```go
type element struct {
	next *element
	val int
}
```

If

```go
List[string]
```

then it becomes

```go
type element struct {
	next *element
	val string
}
```

---

# Generic Methods

Methods work almost exactly the same.

```go
func (lst *List[T]) Push(v T)
```

Notice

```go
List[T]
```

not

```go
List
```

The receiver must include the type parameters.

Inside the method,

everything that was `T` becomes the actual type.

For example,

```go
List[int]
```

turns this

```go
Push(v T)
```

into

```go
Push(v int)
```

---

# Creating Generic Values

```go
lst := List[int]{}
```

means

```
Create a List where T = int
```

Now

```go
lst.Push(10)
```

works.

But

```go
lst.Push("hello")
```

doesn't compile.

Type safety is preserved.

---

# Walking Through `main()`

## Step 1

```go
s := []string{"foo", "bar", "zoo"}
```

Creates a slice of strings.

---

## Step 2

```go
SlicesIndex(s, "zoo")
```

Compiler infers

```
S = []string

E = string
```

The function returns

```
2
```

because `"zoo"` is at index 2.

Output

```
index of zoo: 2
```

---

## Step 3

```go
lst := List[int]{}
```

Creates

```
List<int>
```

---

## Step 4

```go
lst.Push(10)
lst.Push(13)
lst.Push(23)
```

List contents become

```
10 → 13 → 23
```

---

## Step 5

```go
lst.AllElements()
```

Traverses the linked list and builds a slice.

Result

```
[]int{10, 13, 23}
```

Output

```
list: [10 13 23]
```

---

# Final Output

```
index of zoo: 2
list: [10 13 23]
```

---

# Common Generic Constraints

## `any`

Allows every type.

```go
func Print[T any](v T)
```

---

## `comparable`

Allows types that support

```
==
!=
```

Useful for searching and comparing.

```go
func Equal[T comparable](a, b T) bool
```

---

## Custom Constraints

You can define your own constraints.

Example:

```go
type Number interface {
	~int | ~float64
}
```

Then

```go
func Add[T Number](a, b T) T {
	return a + b
}
```

works for both integers and floating-point numbers.

---

# Mental Model

Think of generics as **placeholders for types**.

Instead of writing

```go
func AddInt(a, b int)
```

and

```go
func AddFloat(a, b float64)
```

you write

```go
func Add[T Number](a, b T)
```

and let the compiler substitute the real type.

For example,

```
T = int
```

becomes

```go
Add(int, int)
```

while

```
T = float64
```

becomes

```go
Add(float64, float64)
```

The compiler generates the correct typed version, giving you **code reuse**, **compile-time safety**, and **no need for `interface{}` in many cases**.

---

# Key Takeaways

- **Generics** let you write code that works with multiple types.
- Type parameters are written inside square brackets (`[]`).
- `any` means "any type is allowed."
- `comparable` means the type supports `==` and `!=`.
- `~` allows types with a given underlying type.
- Type inference usually means you don't have to specify type arguments explicitly.
- Generic types (`List[T]`) work just like generic functions.
- Generics provide reusable code while preserving Go's strong static type checking.
