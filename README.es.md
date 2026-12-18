<p align="center"><img src="assets/demo.gif" alt="ARA 2056 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 2056 logo" width="120"></p>

# ARA 2056 — Escenarios del Futuro del Trabajo

**Un mosaico de ocupaciones: qué piezas puede mover realmente la automatización.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara2056/actions/workflows/ci.yml/badge.svg)

## Qué hace

Puntúa ocupaciones por habilidades humanas, exposición a la automatización y acceso a recualificación, generando una nota de resiliencia de transición para planificar habilidades.

- Dark premium dashboard with its own visual metaphor (mosaic), accent #f87171
- Trilingual interface EN (default) / PT / ES with saved preference
- CLI + local JSON API, deterministic offline demo, chart SVG from the code itself

## Interfaz

![ARA 2056](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Cómo ejecutar

Sin dependencias externas. Solo biblioteca estándar. (Go)

```bash
./bin/ara2056 demo
./bin/ara2056 plan exemplo/items.json
./bin/ara2056 grafico assets/grafico.svg
./bin/ara2056 serve   # http://127.0.0.1:20560
make check
```

## Demo determinística

```text
ARA 2056 — Escenarios del Futuro del Trabajo (demo, 2026-12-18)
- Care worker             81.1  high
- Teacher                 79.9  high
- Electrician             71.0  moderate
- Graphic designer        63.2  moderate
- Truck driver            38.7  watch
- Data entry clerk        20.1  low
average 59.0 · top Care worker · 6 items
```

## Ejemplo de entrada

See [`exemplo/items.json`](exemplo/items.json) — Datos ficticios y fijos (fecha de referencia 2026-12-18), totalmente sin conexión. Cada elemento tiene nombre y tres campos numéricos: `human_skill_share` (Habilidades humanas %), `automation_exposure` (Exposición a la automatización %), `retraining_access` (Acceso a recualificación %).

## API local

| Method | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara2056","porta":20560}` (comprobación de salud) |
| GET | `/api/demo` | resumen de la demo determinística |
| POST | `/api/plan` | analiza elementos y devuelve el resumen clasificado `{"items":[...]}` |

## Pruebas

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidad

Funciona solo en `127.0.0.1`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN por defecto, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Las notas de exposición son entradas de escenario, no pronósticos laborales. Las transiciones reales dependen de políticas, sindicatos, empleadores y demanda local.

## Licencia

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
