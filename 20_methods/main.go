// Go supports _methods_ defined on struct types.

package main

import "fmt"

type rect struct {
	width, height int
}

// This `area` method has a _receiver type_ of `*rect`.
func (r *rect) area() int {
	return r.width * r.height
}

// Methods can be defined for either pointer or value
// receiver types. Here's an example of a value receiver.
func (r rect) perim() int {
	return 2*r.width + 2*r.height
}

// *rect receiver type allows struct field modification while rect doesn't
func (r *rect) make_sqr() int {
	if r.width < r.height {
		r.height = r.width
	} else {
		r.width = r.height
	}
	return r.width
}

func main() {
	r := rect{width: 10, height: 5}

	// Here we call the 2 methods defined for our struct.
	fmt.Println("area: ", r.area())
	fmt.Println("perim:", r.perim())
	fmt.Println("sqr:", r.make_sqr())
	fmt.Println("r width:", r.width)

	// Go automatically handles conversion between values
	// and pointers for method calls. You may want to use
	// a pointer receiver type to avoid copying on method
	// calls or to allow the method to mutate the
	// receiving struct.
	rp := &r
	fmt.Println("area: ", rp.area())
	fmt.Println("perim:", rp.perim())
	fmt.Println("sqr:", rp.make_sqr())
	fmt.Println("rp width:", rp.width)
}
