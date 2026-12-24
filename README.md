# impostorwatch alerts

**Tells Stellar developers when a new lookalike package appears.**

![Status](https://img.shields.io/badge/status-planned-lightgrey.svg) [![License](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](LICENSE)

> **Status:** planned. There is no code or data here yet. Work starts when the main tool can run on a schedule and save its results. The main project is [impostorwatch/impostorwatch](https://github.com/impostorwatch/impostorwatch).

## Why this exists

A scan helps only if somebody reads it. A fake package can do harm on its first day, so news of it should reach developers without anyone having to remember to look.

## What we are building

A small program that compares today's [impostorwatch](https://github.com/impostorwatch/impostorwatch) results with yesterday's and sends a message when something matters.

| Change | Who hears about it |
|---|---|
| A package is newly listed as malware | Everyone who subscribed |
| A new lookalike name appears | Maintainers first, for a human check |
| An official package adds an install script (later) | Maintainers first, for a human check |
| Nothing new | Nobody |

## How it fits together

```mermaid
flowchart LR
    A[Yesterday's results] --> C[differ]
    B[Today's results] --> C
    C -->|listed as malware| D[Public channels]
    C -->|new lookalike| E[Maintainers]
    E -->|confirmed and reported| D
```

## Decisions and why

- **Only new things are sent.** Repeating the same list every day teaches people to ignore it.
- **A person checks before anything unconfirmed becomes public.** A wrong alert could damage an honest developer.
- **Each channel is a small plug-in.** Adding one should not touch the code that decides what is new.
- **A failed scan sends a notice to maintainers.** Silence must not be mistaken for "all clear".

## First version

It is finished when all of these are true:

- [ ] It finds what is new between two saved result files.
- [ ] It can print the message instead of sending it.
- [ ] One channel works, through a web request.
- [ ] The same alert is never sent twice, even after a restart.
- [ ] A failed scan is reported to maintainers.

Planned layout:

```text
cmd/alerts/          command line
internal/differ/     what is new?
internal/channels/   one file per channel
testdata/            saved scan results
```

Planned language: Go, to match the main tool.

## Roadmap

| Stage | Work |
|---|---|
| 1 | Compare two files and print the message |
| 2 | First channel |
| 3 | Discord, Telegram, email and RSS |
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
