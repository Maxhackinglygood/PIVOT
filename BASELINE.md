# PIVOT baseline

PIVOT explores how changes to decision weights can alter the ranking of alternatives.

## Run
Requires Go 1.20 or newer. No third-party dependencies.
```sh
GOPROXY=off GOSUMDB=off go test -count=1 ./...
go run .
```

## Current scope
Linear weighted scores, deterministic ranking, single-variable tie boundaries, independent weight intervals and bounded L1 adjustment.

## Known limitations
A tie is not a strict reversal. Bounds are independent, not general coupled constraints. Floating-point precision and extreme inputs require further validation. The CLI demonstrates only a single-variable boundary. Examples are fictional.

## Development direction
Integrate ranking and reversal analysis, investigate numerical reliability, and extend constraint handling. These are possible directions, not completed features.
