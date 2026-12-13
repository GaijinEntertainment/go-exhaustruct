package user

import (
	"decl"
	"through"
)

var (
	_ = decl.Optional{}      // want "type Optional exhaustruct:optional" "field A exhaustruct:optional"
	_ = decl.Fields{}        // want "field A exhaustruct:optional" "field B exhaustruct:enforce" "field Embedded exhaustruct:optional"
	_ = decl.Alias{}         // want "type Alias exhaustruct:optional,enforce" "field A exhaustruct:optional" "field B exhaustruct:enforce" "field Embedded exhaustruct:optional"
	_ = decl.Box[int]{}      // want "field V exhaustruct:enforce"
	_ = through.List{{}}     // want "type Optional exhaustruct:optional" "field A exhaustruct:optional"
	_ = decl.Malformed{}
)

//exhaustruct:ignore
var _ = decl.Embedded{} // want "at exhaustruct:ignore"

//exhaustruct:bogus // want "unknown directive"
var _ = decl.Embedded{}

func local() {
	//exhaustruct:optional
	type local struct {
		A int //exhaustruct:enforce
	}

	_ = local{} // want "type local exhaustruct:optional" "field A exhaustruct:enforce"
}
