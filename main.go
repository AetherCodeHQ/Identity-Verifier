package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Println("usage: identity-verify <identities.json> <name>")
		os.Exit(1)
	}
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	name := os.Args[2]
	// basit hash tabanli identity verification
	h := sha256.Sum256([]byte(name + ":" + string(data)))
	id := hex.EncodeToString(h[:8])
	fmt.Printf("identity: %s\n", id)
	fmt.Printf("hash: %s\n", hex.EncodeToString(h[:]))
	if strings.EqualFold(id[:4], "0000") {
		fmt.Println("verification: STRONG (rare hash prefix)")
	} else {
		fmt.Println("verification: STANDARD")
	}
}
