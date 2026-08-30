# Contributing

## Before you push

```
make check
```

That runs the linters, the unit tests in both languages, and the Ceph placement guardrail. It is the same set CI runs, so a green `make check` should mean a green pull request.

## How the code is laid out

- One struct per file. An interface and its implementation never share a file.
- Every external integration lives behind its own boundary. Business logic never calls an SDK directly.
- Every environment variable is read through `internal/config`, never inline.
- Errors are always wrapped with `%w`, including inside a package.
- Constructors say what they build: `NewBatchRecorder`, not `New`.
- Names are spelled out. `deviceIdentifier`, not `devID`. Initialisms are upper case: `HTTPClient`, `apiURL`.
- Tests sit beside the code they test, in both languages, and are split with `// Arrange`, `// Act`, `// Assert`.

## Changing the feature set

The Go scorer and the Python trainer must compute identical features. When you add or change one:

```
1. change internal/scoring/feature_extractor.go
2. change tools/training/features.py to match
3. make feature-contract        rewrites testdata/feature_contract.json
4. make test                    both sides now assert against the new file
```

If you skip step 3 the tests fail. That is the point.

## Changing a Ceph pool or the cluster topology

```
make guard
```

Any change to `deploy/k8s` that a cluster could not place, or could not recover from a single failure on, fails the build. If you are intentionally shrinking a cluster below the headroom rule, change the pool first and the hardware second, never the other way round.

## Commits and pull requests

Conventional commits: `feat:`, `fix:`, `docs:`, `refactor:`, `test:`, `chore:`, `ci:`. The pull request template asks for what and why in one sentence each. Keep them one sentence each.

Commits are signed. Unsigned commits are rejected on the default branch.
