# evaldiff

Compare two evaluation runs and flag cases whose score dropped by more than a threshold. Each run is a JSON object with a name and a list of case IDs and scores.

```sh
go run . base.json new.json --threshold 0.02
```

Exit code 0 means no regressions, 1 means at least one case regressed, and 2 means the input or arguments were invalid. A drop exactly equal to the threshold is not flagged.
