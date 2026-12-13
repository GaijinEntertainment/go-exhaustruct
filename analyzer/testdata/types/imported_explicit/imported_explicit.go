// Package imported_explicit tests directives written in another package under
// explicit mode, where only an enforce directive selects a type.
package imported_explicit

import (
	"testdata/external"
	"testdata/external/through"
)

func shouldFailImportedEnforcedType() {
	_ = external.EnforcedType{} // want "external.EnforcedType is missing field A"
}

func shouldPassImportedUnmarkedType() {
	_ = external.Simple{}
}

func shouldFailThroughEnforcedType() {
	_ = through.Enforceds{{}} // want "external.EnforcedType is missing field A"
}
