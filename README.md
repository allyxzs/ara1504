# ARA 1504 — Tenant Rights Notebook

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1504 logo">

> Rent, deposit, repairs and notice — checked on one key board.

⚖️ **Honest disclaimer:** educational information only, in plain language. This does **not** replace a lawyer, public defender, Procon, or official court guidance, and it is not legal advice for your specific case. Laws and deadlines change and depend on facts and jurisdiction — confirm with a qualified professional or official source before acting.

## What it does

An apartment key board for Brazilian rentals (Lei do Inquilinato reference rules): deposit (caução) versus the classic 3-month cap, guarantee stacking warnings, repair responsibility split (structural vs. everyday wear), rent-adjustment index notes and notice-period clocks. A dated notebook summary you can take to a lawyer, Procon or the real-estate agency.

### Highlights

- Deposit vs. 3-month cap + guarantee stacking flag
- Repair responsibility split per issue
- Notice clocks and dated notebook summary

## Demo (deterministic, fictional data, reference date 2026-12-18)

```console
$ ./bin/ara1504 demo
ARA 1504 — Tenant Rights Notebook (demo, 2026-12-18)
- deposit 4 months: ABOVE classic 3-month cap ...
```

![screenshot](assets/print.png)

![chart](assets/grafico.svg)

## Run it

Go, standard library only, zero dependencies. The server binds **127.0.0.1:15040** only.

```console
./bin/ara1504 demo
./bin/ara1504 notebook exemplo/aluguel.json
./bin/ara1504 grafico assets/grafico.svg
./bin/ara1504 serve          # http://127.0.0.1:15040/
./bin/ara1504 --version
```

The web interface is fully trilingual (EN/PT/ES selector, preference saved in
`localStorage`, English by default). CLI accepts `--lang en|pt|es` for titles.

## Local API

| Route | Description |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1504","porta":15040}` |
| `GET /api/demo` | deterministic demo result as JSON |
| `POST /api/notebook` | your JSON case (see `exemplo/aluguel.json`) → plain-language result |

## Tests

```console
make check   # tests (incl. EN/PT/ES i18n + README links) + chart diff + demo + example
```

## Privacy

Local-first and private: no account, no telemetry, no CDN, no external network.
Your case data never leaves this machine.

## Honest limits

⚖️ **Honest disclaimer:** educational information only, in plain language. This does **not** replace a lawyer, public defender, Procon, or official court guidance, and it is not legal advice for your specific case. Laws and deadlines change and depend on facts and jurisdiction — confirm with a qualified professional or official source before acting.

Contract clauses, condominium rules and local practice matter; responsibility split is a reference heuristic, not a ruling.

## License

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
