// Package imported tests directives written in another package: on the types
// and fields it declares, and on the types a third package declares and only
// the imported one names.
package imported

import (
	"testdata/external"
	"testdata/external/through"
)

func shouldPassImportedOptionalType() {
	_ = external.OptionalType{}
}

func shouldPassImportedIgnoredType() {
	_ = external.IgnoredType{}
}

func shouldPassImportedOptionalFieldOfAnonymousElement() {
	_ = external.Rows{{A: ""}}
}

func shouldFailImportedRequiredFieldOfAnonymousElement() {
	_ = external.Rows{{}} // want "imported.<anonymous> is missing field A"
}

// The directive beside the anonymous struct of OptionalRows targets the line
// OptionalRows is declared on, and an anonymous element written without its
// type has no position of its own to read a type-level directive at.
func shouldFailImportedOptionalAnonymousElement() {
	_ = external.OptionalRows{{}} // want "imported.<anonymous> is missing field A"
}

func shouldPassImportedOptionalGenericField() {
	_ = external.OptionalNoteBox[int]{V: 1}
}

//exhaustruct:optional
type optionalBoxHolder struct {
	external.EnforcedBox[int]
}

// The holder is optional, so the embedded instance is required only for a
// field enforced under it. That field is declared by the generic type, and the
// instance holds an object of its own for it.
func shouldFailEnforcedFieldUnderEmbeddedInstance() {
	_ = optionalBoxHolder{} // want "imported.optionalBoxHolder is missing field EnforcedBox"
}

// The two terms disagree on whether B is optional, so the constraint has no
// core and the literal is not checked.
func shouldPassImportedShapesWithoutCore[T external.SameShape | external.AlsoSameShape]() T {
	return T{A: 1}
}

func shouldPassLocalTypeOptionalField() {
	type local struct {
		A string
		B string //exhaustruct:optional
	}

	_ = local{A: ""}
}

func shouldPassLocalOptionalType() {
	//exhaustruct:optional
	type local struct {
		A string
	}

	_ = local{}
}

func shouldPassThroughOptionalType() {
	_ = through.Optionals{{}}
}

func shouldPassThroughIgnoredType() {
	_ = through.Ignoreds{"a": {}}
}

func shouldPassThroughFieldDirectives() {
	_ = through.Lists{{Required: ""}}
}

func shouldFailThroughFieldDirectives() {
	_ = through.Lists{{}} // want "external.WithOptionalDirective is missing field Required"
}

func shouldPassThroughAnonymousElement() {
	_ = through.Tables{{{A: ""}}}
}

func shouldPassThroughOptionalAlias() {
	_ = through.OptionalAlias{}
}

func shouldFailThroughPlainAlias() {
	_ = through.PlainAlias{} // want "through.PlainAlias is missing field Required"
}
