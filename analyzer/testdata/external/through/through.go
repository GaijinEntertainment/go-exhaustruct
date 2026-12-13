// Package through declares types built from those of package external, so a
// package importing only this one writes literals of types external declares.
package through

import "testdata/external"

type (
	Optionals []external.OptionalType
	Ignoreds  map[string]external.IgnoredType
	Enforceds []external.EnforcedType
	Lists     []external.WithOptionalDirective
	Tables    []external.Rows
)

//exhaustruct:optional
type OptionalAlias = external.Simple

type PlainAlias = external.WithOptionalDirective
