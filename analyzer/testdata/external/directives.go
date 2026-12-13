package external

// OptionalType, IgnoredType and EnforcedType carry a type-level directive each,
// written in this package and read by the packages that import it.

//exhaustruct:optional
type OptionalType struct {
	A string
}

//exhaustruct:ignore
type IgnoredType struct {
	A string
}

//exhaustruct:enforce
type EnforcedType struct {
	A string
}

// Rows declares its element as an anonymous struct in place. The fields of the
// element are declared here, so their directives are written here too.
type Rows []struct {
	A string
	B string //exhaustruct:optional
}

// OptionalRows writes a type-level directive beside the anonymous struct it
// declares. The struct has no declaration of its own: the directive shares its
// line with the declaration of OptionalRows, which is a slice and never the
// type of a literal checked against it.
type OptionalRows []struct { //exhaustruct:optional
	A string
}

// EnforcedBox enforces a field whose type is the type parameter, so every
// instance holds a field object of its own for it.
type EnforcedBox[T any] struct {
	//exhaustruct:enforce
	V T
}

// OptionalNoteBox makes one field of a generic type optional.
type OptionalNoteBox[T any] struct {
	V    T
	Note T //exhaustruct:optional
}

// SameShape and AlsoSameShape are two declarations of one shape, and only one
// of them makes B optional.
type SameShape struct {
	A int
	//exhaustruct:optional
	B string
}

type AlsoSameShape struct {
	A int
	B string
}
