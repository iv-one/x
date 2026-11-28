# x

[![Go Quality score](https://raw.githubusercontent.com/iv-one/x/quality-history/badges/score.svg)](https://github.com/iv-one/x/blob/quality-history/report.txt)
[![Go Quality grade](https://raw.githubusercontent.com/iv-one/x/quality-history/badges/grade.svg)](https://github.com/iv-one/x/blob/quality-history/report.txt)

Small Go packages: helpers, entity interfaces, per-tenant context and caches,
image checks.

```sh
go get github.com/iv-one/x
```

| Package | What it holds |
| --- | --- |
| `x` | conversions, durations, domains, slices, ids, redacted strings |
| `cache` | generic in-memory caches and a registry that invalidates them together |
| `clock` | a process clock that can run ahead, for testing expiry |
| `cryptox` | random keys and passwords |
| `entity` | the `Entity` / `ID` interfaces and the storage `Scheme` that `protoc-gen-go-entity` generates, with its secondary indexes (`IndexSpec`, `IndexValue`) and their order-preserving encoding (`EncodeIndex*`); `options.proto` annotates messages with their storage options, and fields with their indexes |
| `entity/ids` | the key types an entity's `id` field takes (`ID`, `UUID`, `TenantID`, `SID`, `EmailID`, `TokenID`, `Rel`, `NilID`), proto messages that implement `entity.ID` |
| `errorsx`, `errorsx/raise` | HTTP-shaped errors; errors wrapped with their call site |
| `imagefetch`, `imagex` | fetching and canonicalizing images |
| `tenancy` | the tenant carried in a context, and per-tenant caches |
| `validate` | password, email, image URL and host checks |

## Protos

`entity/options.proto` and `entity/ids/ids.proto` are published to the Buf Schema Registry as
[`buf.build/iv-one/entity`](https://buf.build/iv-one/entity), labeled with each release tag.
A buf workspace takes it with `deps: [buf.build/iv-one/entity]` in `buf.yaml`, then
`buf dep update`; with protoc, put this module's directory on the include path.

`buf generate` regenerates the Go code. CI (`.github/workflows/ci.yml`) tests, lints,
checks the generated code and `buf breaking` against the previous tag. `task release --
vX.Y.Z` pushes main and the tag and waits for CI: the Go module is the tag, and CI pushes
the protos to the BSR labeled `vX.Y.Z` with the `BUF_TOKEN` repository secret.

## License

MIT, see [LICENSE](LICENSE).
