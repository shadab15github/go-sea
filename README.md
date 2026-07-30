# go-sea

A tiny service-inventory CLI, built as a **dependency-remediation test fixture**. It has 4 direct
dependencies, all deliberately pinned to outdated releases with published advisories, and every
vulnerable package is reached from real code so reachability-aware scanners flag it.

Small on purpose: ~250 lines of Go, 4 direct deps, 4 indirect.

## Build & run

```sh
go mod tidy
go build -o go-sea.exe .

./go-sea.exe list                                  # render services.yaml as a table
./go-sea.exe token alice@example.com               # mint an HS256 JWT
./go-sea.exe verify <token>                        # verify a JWT, show claims
./go-sea.exe inspect sample.json services.#.name   # gjson query
```

`GOSEA_SECRET` overrides the HMAC secret (default `dev-secret`).

## Dependencies

| Module | Pinned | Used by | Advisories |
|---|---|---|---|
| `gopkg.in/yaml.v2` | v2.2.1 | `config.go` | 3 |
| `github.com/tidwall/gjson` | v1.6.0 | `inspect.go` | 4 |
| `github.com/golang-jwt/jwt/v4` | v4.4.1 | `token.go` | 2 |
| `github.com/olekukonko/tablewriter` | v0.0.2 | `table.go` | none (outdated only) |

Indirect: `mattn/go-runewidth`, `tidwall/match`, `tidwall/pretty`, `stretchr/testify`.

## Known vulnerabilities

Confirmed with `govulncheck` against the Go vulnerability database. All 9 are **reachable**, not
just present in the graph.

| Advisory | CVE | Module | Fixed in | Reached from |
|---|---|---|---|---|
| GO-2020-0036 | CVE-2019-11254 | yaml.v2 | v2.2.8 | `config.go:32` `yaml.Unmarshal` |
| GO-2021-0061 | CVE-2021-4235 | yaml.v2 | v2.2.3 | `config.go:32` `yaml.Unmarshal` |
| GO-2022-0956 | CVE-2022-3064 | yaml.v2 | v2.2.4 | `config.go:32` `yaml.Unmarshal` |
| GO-2021-0059 | CVE-2020-35380 | gjson | v1.6.4 | `inspect.go:19` `gjson.GetBytes` |
| GO-2022-0957 | CVE-2020-36066 | gjson | v1.6.5 | `inspect.go:19` `gjson.GetBytes` |
| GO-2021-0054 | CVE-2020-36067 | gjson | v1.6.6 | `inspect.go:19` `gjson.GetBytes` |
| GO-2021-0265 | CVE-2021-42248, CVE-2021-42836 | gjson | v1.9.3 | `inspect.go:19` `gjson.GetBytes` |
| GO-2024-3250 | CVE-2024-51744 | golang-jwt/jwt/v4 | v4.5.1 | `token.go:32` `jwt.Parse` |
| GO-2025-3553 | CVE-2025-30204 | golang-jwt/jwt/v4 | v4.5.2 | `token.go:32` `jwt.Parse` |

Scan it yourself:

```sh
go install golang.org/x/vuln/cmd/govulncheck@latest
govulncheck ./...
```

## Remediation

One command clears all 9. **No source changes are required** — the fixed releases are
API-compatible with the pinned ones.

```sh
go get github.com/tidwall/gjson@v1.9.3 \
       gopkg.in/yaml.v2@v2.2.8 \
       github.com/golang-jwt/jwt/v4@v4.5.2 \
       github.com/olekukonko/tablewriter@v0.0.5
go mod tidy
go build ./... && govulncheck ./...
```

This path is verified: `No vulnerabilities found.`, clean build, identical CLI output.

### Notes for whoever writes the fix

- **Minimum vs. latest.** The table's "Fixed in" column is the *lowest* safe version per advisory.
  Per module, the binding floor is the highest of them: gjson `v1.9.3`, yaml.v2 `v2.2.8`,
  jwt/v4 `v4.5.2`. A remediation tool that bumps only to the first advisory's floor
  (e.g. gjson `v1.6.4`) will leave 3 gjson findings open — useful for testing partial fixes.
- **tablewriter has no advisories.** It's here as an outdated-but-clean dependency, so you can tell
  "upgrade for security" apart from "upgrade for freshness". `v0.0.5` is the last API-compatible
  release; **`v1.x` is a breaking rewrite** and will not compile against `table.go`. Good negative
  test for tools that blindly jump to latest.
- **yaml.v2 vs v3.** `gopkg.in/yaml.v3` is a separate module, not an upgrade target. Staying on
  v2.2.8 is the correct in-place fix.
- **jwt/v4 vs v5.** `github.com/golang-jwt/jwt/v5` is a different module path and needs code
  changes. `v4.5.2` is the no-code-change fix.

## Resetting the fixture

To roll back to the vulnerable state after a remediation run:

```sh
go get github.com/tidwall/gjson@v1.6.0 \
       gopkg.in/yaml.v2@v2.2.1 \
       github.com/golang-jwt/jwt/v4@v4.4.1 \
       github.com/olekukonko/tablewriter@v0.0.2
go mod tidy
```

## Layout

```
main.go         CLI dispatch, GOSEA_SECRET
config.go       YAML inventory parsing      -> yaml.v2
table.go        table rendering             -> tablewriter
token.go        JWT mint/verify             -> golang-jwt/jwt
inspect.go      JSON path queries           -> gjson
services.yaml   sample inventory
sample.json     sample JSON for `inspect`
```
