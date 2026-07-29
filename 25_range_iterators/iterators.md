# Go Iterators Explained

Starting with **Go 1.23**, Go introduced **iterators** and the ability to use `range` over **functions**.

Before Go 1.23, you could only use `range` with built-in types like:

- Arrays
- Slices
- Maps
- Strings
- Channels

Now, any type can become iterable by returning an **iterator**.

We'll use this program to understand how iterators work.

---

# The Complete Program

```go
package main

import (
	"fmt"
	"iter"
	"slices"
	"strings"
)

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

func (lst *List[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for e := lst.head; e != nil; e = e.next {
			if !yield(e.val) {
				return
			}
		}
	}
}

func genFib() iter.Seq[int] {
	return func(yield func(int) bool) {
		a, b := 0, 1

		for {
			if !yield(a) {
				return
			}
			a, b = b, a+b
		}
	}
}

func main() {
	lst := List[int]{}
	lst.Push(10)
	lst.Push(13)
	lst.Push(23)

	for e := range lst.All() {
		fmt.Println(e)
	}

	all := slices.Collect(lst.All())
	fmt.Println(all)

	for part := range strings.SplitSeq("go-by-example", "-") {
		fmt.Println(part)
	}

	for n := range genFib() {
		if n >= 10 {
			break
		}
		fmt.Println(n)
	}
}
```

---

# What Is an Iterator?

An **iterator** is simply **something that produces values one at a time**.

Instead of giving you every value at once, it gives them to you **on demand**.

Imagine a vending machine.

Instead of dumping every snack onto the floor,

```
Chips
Cookies
Candy
Juice
```

you press the button and receive one item at a time.

```
→ Chips

→ Cookies

→ Candy

→ Juice
```

That's exactly how an iterator works.

---

# Before Go 1.23

Suppose we had a linked list.

```
10 → 13 → 23
```

To iterate over it, we usually wrote something like

```go
func (lst *List[T]) AllElements() []T
```

which returned

```go
[]int{10,13,23}
```

Then we could do

```go
for _, v := range lst.AllElements() {
	fmt.Println(v)
}
```

This works...

but notice what happened.

The linked list was copied into a slice first.

```
Linked List

10 → 13 → 23

↓

Create Slice

[10 13 23]

↓

Iterate
```

That extra slice costs memory.

---

# With Iterators

Instead of building a slice,

we simply produce one value whenever someone asks for it.

```
Linked List

10 → 13 → 23

↓

Iterator

↓

10

↓

13

↓

23
```

Nothing extra is allocated.

---

# The New `iter` Package

Go provides a package named

```go
import "iter"
```

The most common iterator type is

```go
iter.Seq[T]
```

Think of it as

> "Something that can produce values of type T."

For example

```go
iter.Seq[int]
```

means

```
Produces integers
```

while

```go
iter.Seq[string]
```

means

```
Produces strings
```

---

# Understanding `iter.Seq`

This is the heart of the entire feature.

```go
iter.Seq[T]
```

is actually defined as a function type.

Conceptually,

```go
type Seq[T any] func(yield func(T) bool)
```

You don't need to memorize the exact definition.

Just remember:

```
Iterator
↓

A function

↓

that receives another function

↓

called yield
```

This may look strange, but it's simply **a function calling another function repeatedly**.

---

# The `All()` Method

```go
func (lst *List[T]) All() iter.Seq[T]
```

Instead of returning a slice,

it returns an iterator.

The body is

```go
return func(yield func(T) bool) {
```

This means

> Return a function.

So `All()` doesn't immediately iterate anything.

It returns a function that **knows how** to iterate.

---

# Understanding `yield`

This line scares many beginners.

```go
yield func(T) bool
```

Let's simplify it.

It means

```
yield

↓

is a function

↓

takes one value of type T

↓

returns true or false
```

If

```
T = int
```

then

```go
yield
```

is equivalent to

```go
func(int) bool
```

Example

```go
yield(10)
```

returns

```
true
```

or

```
false
```

---

# What Does `yield` Do?

Think of `yield` as

> "Give this value to whoever is looping."

Example

```
Iterator

↓

yield(10)

↓

for-range receives 10

↓

yield(13)

↓

for-range receives 13

↓

yield(23)

↓

for-range receives 23
```

The iterator never prints anything itself.

It simply hands values to the loop.

---

# Walking Through `All()`

```go
for e := lst.head; e != nil; e = e.next {
	if !yield(e.val) {
		return
	}
}
```

Suppose our list is

```
10 → 13 → 23
```

Iteration looks like this.

```
Current

10

↓

yield(10)

↓

Current

13

↓

yield(13)

↓

Current

23

↓

yield(23)

↓

End
```

Notice that the iterator never stores the values.

It simply produces them one at a time.

---

# Why Does `yield` Return `bool`?

This allows **early termination**.

Suppose someone writes

```go
for e := range lst.All() {
	break
}
```

The loop stops immediately.

Go internally tells the iterator

```
Stop.

Don't produce any more values.
```

That causes

```go
yield(...)
```

to return

```
false
```

which makes

```go
return
```

execute.

---

# Using `range`

The new syntax is

```go
for e := range lst.All() {
	fmt.Println(e)
}
```

This looks exactly like ranging over a slice.

Internally,

Go repeatedly calls the iterator.

```
Iterator

↓

yield(10)

↓

e = 10

↓

yield(13)

↓

e = 13

↓

yield(23)

↓

e = 23
```

---

# `slices.Collect`

Suppose you actually want a slice.

Instead of writing code yourself,

Go provides

```go
slices.Collect()
```

Example

```go
all := slices.Collect(lst.All())
```

Internally it does something similar to

```go
var result []int

for x := range iterator {
	result = append(result, x)
}
```

Result

```
[10 13 23]
```

---

# `strings.SplitSeq`

Older Go versions had

```go
strings.Split()
```

which creates

```go
[]string
```

Example

```go
strings.Split("go-by-example","-")
```

produces

```
["go","by","example"]
```

Notice the slice is built first.

```
String

↓

Slice

↓

Loop
```

---

Go 1.23 introduced

```go
strings.SplitSeq()
```

Instead,

```
String

↓

Iterator

↓

"go"

↓

"by"

↓

"example"
```

No slice is created.

Example

```go
for part := range strings.SplitSeq("go-by-example", "-") {
	fmt.Println(part)
}
```

Output

```
go
by
example
```

---

# Infinite Iterators

An iterator doesn't need to end.

Consider

```go
func genFib() iter.Seq[int]
```

Inside,

```go
for {
```

runs forever.

The Fibonacci sequence is

```
0
1
1
2
3
5
8
13
21
34
...
```

Every iteration

```go
yield(a)
```

produces one number.

---

# Walking Through `genFib()`

Initially

```
a = 0
b = 1
```

Output

```
yield(0)
```

Update

```
a = 1
b = 1
```

Output

```
yield(1)
```

Update

```
a = 1
b = 2
```

Output

```
yield(1)
```

Update

```
a = 2
b = 3
```

Output

```
yield(2)
```

Sequence

```
0
1
1
2
3
5
8
13
...
```

---

# Breaking an Infinite Iterator

Main contains

```go
for n := range genFib() {
	if n >= 10 {
		break
	}

	fmt.Println(n)
}
```

Output

```
0
1
1
2
3
5
8
```

When

```
13
```

is produced,

the loop executes

```go
break
```

The iterator receives

```
yield(...) == false
```

and exits immediately.

This prevents infinite loops from running forever.

---

# Walking Through `main()`

## Step 1

Create the list.

```
10 → 13 → 23
```

---

## Step 2

```go
for e := range lst.All()
```

Produces

```
10

13

23
```

---

## Step 3

```go
slices.Collect(lst.All())
```

Creates

```
[10 13 23]
```

---

## Step 4

```go
strings.SplitSeq()
```

Produces

```
go

by

example
```

---

## Step 5

```go
genFib()
```

Produces

```
0
1
1
2
3
5
8
13
...
```

Loop stops after

```
8
```

because

```
13 >= 10
```

---

# Final Output

```
10
13
23

all: [10 13 23]

part: go
part: by
part: example

0
1
1
2
3
5
8
```

---

# Why Are Iterators Useful?

They avoid creating intermediate slices.

Instead of

```
Data

↓

Slice

↓

Loop
```

they become

```
Data

↓

Iterator

↓

Loop
```

Benefits:

- Less memory usage
- Lazy evaluation (produce values only when needed)
- Can represent infinite sequences
- Works naturally with `range`
- Integrates with helper functions like `slices.Collect`

---

# Mental Model

Think of an iterator as a **value generator**.

Instead of saying

> "Here's every value."

it says

> "Ask me for the next one."

The `yield` function is simply the iterator's way of handing each value to the `for ... range` loop.

In Go 1.23, any type can become iterable by returning an `iter.Seq[T]`, allowing it to work seamlessly with `range` just like slices, maps, channels, and strings.
