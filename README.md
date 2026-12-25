# impostorwatch alerts

**Tells Stellar developers when a new lookalike package appears.**

[![CI](https://github.com/impostorwatch/alerts/actions/workflows/ci.yml/badge.svg)](https://github.com/impostorwatch/alerts/actions/workflows/ci.yml) [![Malware check](https://github.com/impostorwatch/alerts/actions/workflows/malware.yml/badge.svg)](https://github.com/impostorwatch/alerts/actions/workflows/malware.yml) ![Status](https://img.shields.io/badge/status-early%20version-yellow.svg) [![License](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](LICENSE)

> **Status:** the program works with one kind of channel, a webhook in Slack's format. We have tested it against a local test server, not yet against Slack itself. The main project is [impostorwatch/impostorwatch](https://github.com/impostorwatch/impostorwatch).

## Why this exists

A scan helps only if somebody reads it. A fake package can do harm on its first day, so news of it should reach developers without anyone having to remember to look.

## Try it

You need [Go](https://go.dev/dl/) 1.25 or newer. This prints the messages for an invented scan and sends nothing:

```bash
git clone https://github.com/impostorwatch/alerts
cd alerts
go run ./cmd/alerts send --sample
```

```text
--- to public
impostorwatch: 1 package is now listed as malware in a public security database. Do not install:

- stelar-sdk: listed as malware by OSV: MAL-2026-19167; ...

--- to maintainers
impostorwatch: 1 new name looks like an official package. This is about the name only and is not an accusation. ...
```

## Send real messages

1. Create two incoming webhooks in Slack or Mattermost: one for everybody, one for maintainers.
2. Put their secret addresses in the variables `PUBLIC_WEBHOOK` and `MAINTAINER_WEBHOOK`.
3. Remember the first scan without sending it. Otherwise everybody gets a list of old news:

```bash
impostorwatch scan --json | alerts accept
```

4. Run this on a schedule:

```bash
impostorwatch scan --json | alerts send
```

## What it does

A small program that remembers which [impostorwatch](https://github.com/impostorwatch/impostorwatch) results it has seen and sends a message when something matters.

| Change | Who hears about it |
|---|---|
| A package is newly listed as malware | Everyone who subscribed |
| A new lookalike name appears | Maintainers first, for a human check |
| An official package adds an install script (later) | Maintainers first, for a human check |
| Some names could not be checked, or the scan failed | Maintainers, once until it works again |
| Nothing new | Nobody |

## How it fits together

```mermaid
flowchart LR
    A[state.json<br/>what we saw before] --> C[alerts]
    B[Today's results] --> C
    C -->|listed as malware| D[Public channels]
    C -->|new lookalike| E[Maintainers]
    E -.->|confirmed and reported, planned| D
```

## Decisions and why

- **Saved first, sent second.** If the network is down, the message waits in `state.json` and goes out next time.
- **Only new things are sent.** Repeating the same list every day teaches people to ignore it.
- **A person checks before anything unconfirmed becomes public.** A wrong alert could damage an honest developer.
- **Each channel is a small plug-in.** Adding one should not touch the code that decides what is new.
- **A failed scan sends a notice to maintainers.** Silence must not be mistaken for "all clear".

## What works and what does not

| Works | Not yet |
|---|---|
| Separate messages for the public and for maintainers | A command to publish a confirmed suspect |
| One channel: a webhook in Slack's format | Discord, Telegram, email and RSS |
| Never the same news twice, and nothing lost when sending fails | Choosing which packages to follow |
| A failed scan is reported once | A reminder when the failure lasts |

Do not run two copies with the same `state.json` at the same time.

## Project structure

```text
cmd/alerts/          command line
internal/notes/      what is new, who hears about it, and the text
internal/outbox/     remembers what was sent and keeps what was not
internal/channel/    one file per channel
internal/sample/     invented results, the same as impostorwatch's own sample
```

## Tests

```bash
go vet ./...
go test -race ./...
```

The tests use a local test server. They never contact Slack. GitHub also checks that the sample here equals the sample of the main tool.

## Roadmap

| Stage | Work |
|---|---|
| 1 (done) | Find what is new, print it, and send it to one channel |
| 2 | Discord and RSS |
| 3 | Telegram and email |
| 4 | Choose which packages to follow |

## Contributing

Read [CONTRIBUTING.md](CONTRIBUTING.md) first. In short: pick an open issue, say you are taking it, keep the pull request to that one issue, and include a test.

We plan to apply to the [Stellar Wave on Drips](https://www.drips.network/wave/stellar), where contributors earn points for finished issues. **This repository is not listed there yet.** Until it is, contributions are welcome but earn no Drips points.

## Security

Please do not open a public issue about a security problem. [SECURITY.md](SECURITY.md) explains what to do.

## Related projects

This is one of six open-source projects that help people check whether the Stellar software they depend on is safe. Each one works alone.

| Project | Problem it looks at |
|---|---|
| [auditmatch](https://github.com/auditmatch/auditmatch) | Audited code that changed after the audit |
| [domainwarden](https://github.com/domainwarden/domainwarden) | Project websites taken over by attackers |
| [forkready](https://github.com/forkready/forkready) | Apps that break when the network upgrades |
| [ledgersentry](https://github.com/ledgersentry/ledgersentry) | Ledger data that no longer adds up |
| [contractcontact](https://github.com/contractcontact/contractcontact) | Contracts with no way to reach their owner |

## License

[Apache License 2.0](LICENSE)
