// Package stdlib exercises literals of standard library types.
//
// Standard library sources carry no exhaustruct directives, so their
// definitions are resolved as directive-free. That applies to directives only:
// the structs themselves are checked like any other.
package stdlib

import (
	"net"
	"strings"
	"sync"
)

func shouldFailEmpty() {
	_ = net.TCPAddr{} // want "net.TCPAddr is missing fields IP, Port, Zone"
}

func shouldFailPartial() {
	_ = net.TCPAddr{IP: nil} // want "net.TCPAddr is missing fields Port, Zone"
}

func shouldPassFullyDefined() {
	_ = net.TCPAddr{IP: nil, Port: 0, Zone: ""}
}

// Unexported fields of another package are not required, so these literals are
// reported by neither this analyzer nor the compiler.
func shouldPassUnexportedOnly() {
	_ = strings.Builder{}
	_ = sync.Mutex{}
}
