# delta

A minimal terminal AI coding agent written in Go.

Built on top of [LibreCode](https://github.com/omarluq/librecode). Designed to be the middle ground between [Pi](https://pi.dev/) and [OpenCode](https://opencode.ai/) — more capable than a bare REPL, less opinionated than a full IDE assistant.

## Install

```bash
go install github.com/PUT-Request/delta@latest
```

## Config

Drop a `config.yaml` in `~/.delta/`:

```yaml
assistant:
  base_url: "http://your-api/v1"
  api_key: "sk-..."
  model: "your-model"
  context_window: 1000000
```

## Run

```bash
delta
```
