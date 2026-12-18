# ARA 1504 — Cuaderno de Derechos del Inquilino

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1504 logo">

> Alquiler, depósito, reparaciones y aviso — verificados en un tablero de llaves.

⚖️ **Aviso honesto:** información educativa en lenguaje sencillo. Esto **no** sustituye a un abogado, defensor público, organismo de consumo ni orientación oficial del tribunal, y no es asesoramiento jurídico para su caso concreto. Las leyes y plazos cambian y dependen de los hechos y la jurisdicción — confirme con un profesional calificado o fuente oficial antes de actuar.

## Qué hace

Un tablero de llaves de apartamento para alquileres en Brasil (reglas de referencia de la Lei do Inquilinato): depósito versus el techo clásico de 3 meses, alertas de garantías acumuladas, división de reparaciones, notas de índice de reajuste y relojes de aviso. Un resumen fechado para llevar a un abogado u organismo de consumo.

### Destacados

- Depósito vs. techo de 3 meses + alerta de garantías acumuladas
- División de responsabilidad por reparación
- Relojes de aviso y resumen fechado del cuaderno

## Demo (determinista, datos ficticios, fecha de referencia 2026-12-18)

```console
$ ./bin/ara1504 demo
ARA 1504 — Cuaderno de Derechos del Inquilino (demo, 2026-12-18)
- depósito 4 meses: SOBRE el techo clásico de 3 meses ...
```

![screenshot](assets/print.png)

![chart](assets/grafico.svg)

## Cómo ejecutarlo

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

## Pruebas

```console
make check   # tests (incl. EN/PT/ES i18n + README links) + chart diff + demo + example
```

## Privacidad

Local-first and private: no account, no telemetry, no CDN, no external network.
Your case data never leaves this machine.

## Límites honestos

⚖️ **Aviso honesto:** información educativa en lenguaje sencillo. Esto **no** sustituye a un abogado, defensor público, organismo de consumo ni orientación oficial del tribunal, y no es asesoramiento jurídico para su caso concreto. Las leyes y plazos cambian y dependen de los hechos y la jurisdicción — confirme con un profesional calificado o fuente oficial antes de actuar.

Las cláusulas del contrato, reglas del condominio y práctica local importan; la división de responsabilidad es una heurística de referencia, no una decisión.

## Licencia

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
