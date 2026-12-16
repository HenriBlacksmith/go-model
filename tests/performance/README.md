# Performance tests

k6 scenarios mirroring [python-model](https://github.com/HenriBlacksmith/python-model) `tests/performance`.

- `smoke.js`: 1 VU for 30s, sanity and latency baseline
- `load.js`: ramp to 30 VUs over ~4 minutes, sustained load
- `common.js`: shared `BASE_URL` / Hydra authentication helpers and availability thresholds
- `compare.py`: renders a Markdown delta table between two `--summary-export` files

Authentication is not enforced yet in go-model, so scenarios run anonymously by default.
Provide `K6_CLIENT_ID` and `K6_CLIENT_SECRET` to authenticate against Hydra once auth is ported.

## Run locally

```
make perf-smoke
make perf-load
```

Both require the dependencies from `make run-dependencies` and the API started with `make run`.
`BASE_URL` selects another target.
