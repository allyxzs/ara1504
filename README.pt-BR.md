# ARA 1504 — Caderno de Direitos do Inquilino

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1504 logo">

> Aluguel, caução, reparos e aviso — conferidos num quadro de chaves.

⚖️ **Ressalva honesta:** informação educativa em linguagem simples. Isto **não** substitui advogado, defensoria pública, Procon ou orientação oficial do tribunal, e não é aconselhamento jurídico para o seu caso concreto. Leis e prazos mudam e dependem dos fatos e da jurisdição — confirme com profissional qualificado ou fonte oficial antes de agir.

## O que faz

Um quadro de chaves de apartamento para aluguéis no Brasil (regras de referência da Lei do Inquilinato): caução versus o teto clássico de 3 meses, alertas de garantias acumuladas, divisão de responsabilidade por reparos (estrutural vs. desgaste do dia a dia), notas de índice de reajuste e relógios de aviso. Um resumo datado para levar a advogado, Procon ou imobiliária.

### Destaques

- Caução vs. teto de 3 meses + alerta de garantias acumuladas
- Divisão de responsabilidade por reparo
- Relógios de aviso e resumo datado do caderno

## Demo (determinística, dados fictícios, data de referência 2026-12-18)

```console
$ ./bin/ara1504 demo
ARA 1504 — Caderno de Direitos do Inquilino (demo, 2026-12-18)
- caução 4 meses: ACIMA do teto clássico de 3 meses ...
```

![screenshot](assets/print.png)

![chart](assets/grafico.svg)

## Como rodar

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

## API local

| Route | Description |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1504","porta":15040}` |
| `GET /api/demo` | deterministic demo result as JSON |
| `POST /api/notebook` | your JSON case (see `exemplo/aluguel.json`) → plain-language result |

## Testes

```console
make check   # tests (incl. EN/PT/ES i18n + README links) + chart diff + demo + example
```

## Privacidade

Local-first and private: no account, no telemetry, no CDN, no external network.
Your case data never leaves this machine.

## Limites honestos

⚖️ **Ressalva honesta:** informação educativa em linguagem simples. Isto **não** substitui advogado, defensoria pública, Procon ou orientação oficial do tribunal, e não é aconselhamento jurídico para o seu caso concreto. Leis e prazos mudam e dependem dos fatos e da jurisdição — confirme com profissional qualificado ou fonte oficial antes de agir.

Cláusulas do contrato, regras do condomínio e prática local importam; a divisão de responsabilidade é heurística de referência, não decisão.

## Licença

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
