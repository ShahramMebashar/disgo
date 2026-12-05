// Command parity maintains the Discourse parity inventory.
package main

import (
	"flag"
	"fmt"
	"os"

	"app/parity"
)

func main() {
	if len(os.Args) < 2 || os.Args[1] != "inventory" {
		fmt.Fprintln(os.Stderr, "usage: parity inventory [-ref dir] [-routes file] [-units dir] [-milestones file]")
		os.Exit(2)
	}
	fs := flag.NewFlagSet("inventory", flag.ExitOnError)
	ref := fs.String("ref", "_reference/discourse", "Discourse reference tree")
	routes := fs.String("routes", "parity/sources/routes.json", "routes.json")
	units := fs.String("units", "parity/units", "units directory")
	ms := fs.String("milestones", "parity/milestones.yaml", "milestones file")
	fs.Parse(os.Args[2:])
	if err := parity.RunInventory(*ref, *routes, *units, *ms); err != nil {
		fmt.Fprintln(os.Stderr, "parity:", err)
		os.Exit(1)
	}
}
