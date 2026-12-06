---
title: "Contributing & Troubleshooting"
weight: 60
---

# Contributing & Troubleshooting

## Local Verification

```sh
go test -race ./...
go vet ./...
git submodule update --init --recursive
hugo --source docs --minify
python3 docs/scripts/verify-site.py
```

CLI scaffolding under `cmd/rpgtextbox` is generated via `go generate ./cli/...` (`arran4/go-subcommand`).
