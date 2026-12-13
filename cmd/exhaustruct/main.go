package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"runtime/debug"

	"golang.org/x/tools/go/analysis/singlechecker"

	"dev.gaijin.team/go/exhaustruct/v5/analyzer"
)

func main() {
	a := analyzer.NewAnalyzer()

	// constraint: x/tools serves only the -V=full that go vet sends and rejects
	// the bare -V its help lists (golang/go#57716)
	if len(os.Args) == 2 && (os.Args[1] == "-V" || os.Args[1] == "--V") {
		if _, err := fmt.Fprintf(os.Stdout, "%s version %s\n", a.Name, mainVersion()); err != nil {
			log.Fatal(err)
		}

		return
	}

	// go vet passes -unsafeptr to every vettool; register a stub so flag
	// parsing does not fail when invoked via go vet -vettool.
	flag.Bool("unsafeptr", false, "")

	singlechecker.Main(a)
}

func mainVersion() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "(unknown)"
	}

	return info.Main.Version
}
