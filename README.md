# diskguard

Disk usage guard for mount points. `diskguard` checks each path, prints a
one-line report, and exits non-zero when usage crosses the configured ceiling.

## Quick start

```sh
go build -o diskguard .
./diskguard /var --max 85
```

```text
ok    /var                       62.4% (limit 85.0%)
```

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--max` | `85` | Fail when used space is at or above this percentage. A trailing `%` is accepted. |
| `--list` | empty | Read mount paths from a file, one per line. Blank lines and `#` comments are skipped. |
| `--quiet` | `false` | Print only mounts that exceed the limit. |

Positional arguments are treated as mount paths. When none are given, paths
are read from standard input using the same line format as `--list`.

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Every checked mount is below the limit. |
| `1` | At least one mount reached the limit. |
| `2` | Bad flags, unreadable path, or no mount paths supplied. |

## Sample input and output

```sh
printf '/var\n/tmp\n' | ./diskguard --max 70
```

```text
ok    /var                       62.4% (limit 70.0%)
over  /tmp                       91.8% (limit 70.0%)
```

## How it works

Usage comes from `statfs` on each path: total blocks minus available blocks,
divided by total blocks. Available blocks rather than free blocks are used, so
reserved space counts as used and the numbers line up with `df` output.

## Tests

```sh
go test ./...
go vet ./...
```
