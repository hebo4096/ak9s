# Cluster detail scroll (j/k/arrows)

On **cluster detail**, `j` / `k` and `↑` / `↓` must scroll through long sections (e.g. General → Node Pools).

## Driving it with ak9s-verify

Preconditions: ≥1 AKS cluster.

```sh
ak9s-verify drive --feature cluster-detail-scroll
```

Proves: open detail, `j` reveals **Node Pools**, `k` returns **General**, arrow-down scrolls again.
