# stefan-fr

stefan-fr is a Go one-dimensional Stefan solidification front calculator. It
computes the Stefan number from material and boundary temperatures, solves the
similarity equation `sqrt(pi)*lambda*exp(lambda^2)*erf(lambda) = Ste` for the
front constant, and returns front position `s = 2*lambda*sqrt(alpha*t)` and
wall heat flux. The service is available through HTTP JSON endpoints and CLI
subcommands with no web page.

## Usage

Run the HTTP server:

```bash
go run . serve -addr :8080
```

Evaluate from the command line:

```bash
go run . lambda -Ste 0.13
go run . front -c 2090 -L 334000 -k 2.22 -alpha 1.16e-6 -T_w -10 -T_f 0 -t 3600
```

Run the ice-wall example:

```bash
go run . example -file example/ice-wall.json
```

After one hour the ice layer is on the order of centimeters.

## HTTP API

```text
POST /api/lambda  {"Ste":0.13}
POST /api/front   {"c":2090,"L":334000,"k":2.22,"alpha":1.16e-6,"T_w":-10,"T_f":0,"t":3600}
GET  /health
```

Non-positive alpha or latent heat, or a wall temperature at or above the
freezing point, returns an error body with HTTP 400.

## Code Layout

```text
internal/stefan    similarity root, front, validation, analysis
internal/material  common phase-change materials
internal/phase     interface speed, heat removal, dimensionless checks
internal/timescale time-for-thickness and front series
internal/table     front tables and CSV
internal/verify    residual, sqrt(t), wall rejection checks
internal/server    HTTP handlers and JSON responses
internal/cli       subcommand parsing and terminal output
example/           offline scenario JSON files
```

## Build and Test

```bash
export GOTOOLCHAIN=local CGO_ENABLED=0
go build ./...
go test ./...
```

The Dockerfile builds the server binary and starts it on port 8080.
