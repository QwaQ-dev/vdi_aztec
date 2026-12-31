// vdi-commitment checks an operator set for the on-chain verifier and prints what the
// consumer contract needs at deployment: the set id and the set commitment.
//
//	go run ./cmd/vdi-commitment operator_set.json
//
// It refuses sets the circuit cannot verify (anything but 3-of-5), duplicate or off-curve
// keys. Run it BEFORE deploying a consumer: the commitment is immutable on chain.
package main

import (
	"fmt"
	"os"

	"github.com/QwaQ-dev/vdi_aztec/internal/quorum"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: vdi-commitment operator_set.json")
		os.Exit(2)
	}
	set, err := quorum.LoadSet(os.Args[1]) // checks ids, on-curve keys, distinct keys, threshold
	if err != nil {
		fmt.Fprintln(os.Stderr, "operator set:", err)
		os.Exit(1)
	}
	c, err := set.Commitment() // checks 3-of-5
	if err != nil {
		fmt.Fprintln(os.Stderr, "operator set:", err)
		os.Exit(1)
	}
	fmt.Printf("operator_set_id:        %d\n", set.ID)
	fmt.Printf("operators / threshold:  %d of %d\n", set.Threshold, set.Size())
	fmt.Printf("operator_set_commitment: 0x%064x\n", c)
	fmt.Println("\nconstructor(network, feed, schema, set_id, commitment, kind, scale, aggregation, ttl, age)")
	fmt.Println("operator index in an attestation = position of the operator in ascending id order:")
	for i, o := range set.Operators() {
		fmt.Printf("  index %d = operator %d\n", i, o.ID)
	}
}
