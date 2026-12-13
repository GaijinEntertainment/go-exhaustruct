package decl

// A field declared on the line of its type reads the directives of that line.
//
//exhaustruct:optional
type Optional struct{ A int } // want Optional:"exhaustruct:optional" A:"exhaustruct:optional"

type Fields struct {
	A int //exhaustruct:optional // want A:"exhaustruct:optional"
	//exhaustruct:enforce
	B        int // want B:"exhaustruct:enforce"
	C        int
	Embedded //exhaustruct:optional // want Embedded:"exhaustruct:optional"
}

type Embedded struct{ X int }

//exhaustruct:optional,enforce
type Alias = Fields // want Alias:"exhaustruct:optional,enforce"

type Box[T any] struct {
	V T //exhaustruct:enforce // want V:"exhaustruct:enforce"
}

// A type parameter and a function declare nothing a lookup asks for.
//
//exhaustruct:optional
func Generic[T any]() {}

// A variable is no declaration a lookup asks for either.
//
//exhaustruct:ignore
var Value = Fields{}

func Local() {
	//exhaustruct:ignore
	type local struct{ A int } // want local:"exhaustruct:ignore" A:"exhaustruct:ignore"

	_ = local{}
}

//exhaustruct:bogus
type Malformed struct{ A int }
