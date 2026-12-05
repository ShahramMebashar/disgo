# JS-runtime spike (ADR 0005)

Runs the reference PrettyText bundle in goja, v8go and a Node sidecar over the cooking corpus (`cook/corpus/`).

The v8go engine links V8 through cgo and is built only with `-tags v8go`, so the default `go build/vet/test ./...` never compiles V8.

```
make oracle-up
spike/cook/fetch-bundle.sh                      # bundle/ from the reference
go test -count=1 ./spike/cook/                  # goja + pure tests
go test -count=1 -tags v8go ./spike/cook/       # adds the v8go tests
make spike-cook                                 # regenerates results.json and the soak files
```

`make spike-cook` runs (see `results.json` "command"):

```
go build -tags v8go -o /tmp/cookspike ./spike/cook/cmd/cookspike
/tmp/cookspike -engines goja,v8go,node -corpus cook/corpus/spec.jsonl,cook/corpus/generated.jsonl,cook/corpus/probes.jsonl -sample 1000 -sample-engines goja -seed 1 -recycle 1000 -out spike/cook/results.json
/tmp/cookspike -no-reset -engines v8go -recycle 1000 -soak 100000 -corpus cook/corpus/generated.jsonl -out spike/cook/soak-v8go-recycle1000.json
/tmp/cookspike -no-reset -engines v8go -recycle 250 -soak 100000 -corpus cook/corpus/generated.jsonl -out spike/cook/soak-v8go-recycle250.json
```

- Each engine runs in a fresh subprocess, so its peak RSS is its own.
- Engine output goes through the reference `PrettyText.cleanup` (`POST /disgo-oracle/cleanup`), outside the timed section, before it is compared with `htmlnorm.Diff`. Scoring therefore needs the oracle up, and the reference is reset to the `basic` fixture first.
- `-recycle N` re-creates the v8go isolate and context every N cooks. The re-init happens inside the timed cook that triggers it.
- `-soak N` skips scoring. It cooks generated.jsonl in a loop N times and samples the current RSS every `-soak-every` cooks.
