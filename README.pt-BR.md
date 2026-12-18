<p align="center"><img src="assets/demo.gif" alt="ARA 2056 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 2056 logo" width="120"></p>

# ARA 2056 — Cenários do Futuro do Trabalho

**Um mosaico de ocupações: quais peças a automação realmente move.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara2056/actions/workflows/ci.yml/badge.svg)

## O que faz

Pontua ocupações pela parcela de habilidades humanas, exposição à automação e acesso a requalificação, gerando uma nota de resiliência de transição para planejar movimentos de habilidades.

- Dark premium dashboard with its own visual metaphor (mosaic), accent #f87171
- Trilingual interface EN (default) / PT / ES with saved preference
- CLI + local JSON API, deterministic offline demo, chart SVG from the code itself

## Interface

![ARA 2056](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Como rodar

Sem dependências externas. Só biblioteca padrão. (Go)

```bash
./bin/ara2056 demo
./bin/ara2056 plan exemplo/items.json
./bin/ara2056 grafico assets/grafico.svg
./bin/ara2056 serve   # http://127.0.0.1:20560
make check
```

## Demo determinística

```text
ARA 2056 — Cenários do Futuro do Trabalho (demo, 2026-12-18)
- Care worker             81.1  high
- Teacher                 79.9  high
- Electrician             71.0  moderate
- Graphic designer        63.2  moderate
- Truck driver            38.7  watch
- Data entry clerk        20.1  low
average 59.0 · top Care worker · 6 items
```

## Exemplo de entrada

See [`exemplo/items.json`](exemplo/items.json) — Dados fictícios e fixos (data de referência 2026-12-18), totalmente offline. Cada item tem nome e três campos numéricos: `human_skill_share` (Parcela de habilidades humanas %), `automation_exposure` (Exposição à automação %), `retraining_access` (Acesso a requalificação %).

## API local

| Method | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara2056","porta":20560}` (verificação de saúde) |
| GET | `/api/demo` | resumo da demo determinística |
| POST | `/api/plan` | analisa itens e devolve o resumo classificado `{"items":[...]}` |

## Testes

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidade

Roda só em `127.0.0.1`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

Notas de exposição são entradas de cenário, não previsões do mercado de trabalho. Transições reais dependem de políticas, sindicatos, empregadores e demanda local.

## Licença

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
