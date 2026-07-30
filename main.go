// Command go-sea is a small inventory CLI used as a dependency-scanning fixture.
// It deliberately pins outdated releases of its four direct dependencies; see README.md.
package main

import (
	"fmt"
	"os"
)

const usage = `go-sea - tiny service inventory CLI

usage:
  go-sea list [config.yaml]           render the service inventory as a table
  go-sea token <subject>              mint an HS256 JWT for a subject
  go-sea verify <token>               verify a JWT and show its claims
  go-sea inspect <file.json> <path>   query a JSON file with a gjson path

env:
  GOSEA_SECRET   HMAC secret for token/verify (default: "dev-secret")
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}

	var err error
	switch os.Args[1] {
	case "list":
		path := "services.yaml"
		if len(os.Args) > 2 {
			path = os.Args[2]
		}
		err = runList(path)
	case "token":
		if len(os.Args) < 3 {
			err = fmt.Errorf("token: missing subject")
			break
		}
		err = runToken(os.Args[2])
	case "verify":
		if len(os.Args) < 3 {
			err = fmt.Errorf("verify: missing token")
			break
		}
		err = runVerify(os.Args[2])
	case "inspect":
		if len(os.Args) < 4 {
			err = fmt.Errorf("inspect: need <file.json> and <path>")
			break
		}
		err = runInspect(os.Args[2], os.Args[3])
	case "-h", "--help", "help":
		fmt.Print(usage)
		return
	default:
		err = fmt.Errorf("unknown command %q", os.Args[1])
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func secret() []byte {
	if s := os.Getenv("GOSEA_SECRET"); s != "" {
		return []byte(s)
	}
	return []byte("dev-secret")
}
