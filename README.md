# ARA 1484 — Ground Observatories Atlas

**English** · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1484 logo">

> Sixteen mountain domes, ranked by the sky they keep.

## What it does

A local atlas of 16 great ground observatories — Mauna Kea, Paranal, Roque de los Muchachos, Hanle and more — under a mountain-dome skyline, filterable by hemisphere, country and altitude, with a transparent site score blending clear nights, altitude and seeing. Highlights in English, Português and Español.

![print](assets/print.png)

## Deterministic offline demo

```console
$ ./bin/ara1484 demo
ARA 1484 — Ground Observatories Atlas (demo, 2026-12-18)
- Mauna Kea                 4205 m  USA (Hawaii)     seeing 0.5"  300 clear nights  score 83.6
- Hanle                     4500 m  India            seeing 0.9"  270 clear nights  score 77.2
- Cerro Paranal             2635 m  Chile            seeing 0.7"  330 clear nights  score 75.7
- Cerro Pachón              2715 m  Chile            seeing 0.7"  320 clear nights  score 74.8
- Las Campanas              2380 m  Chile            seeing 0.7"  320 clear nights  score 72.5
- Roque de los Muchachos    2396 m  Spain (La Palma) seeing 0.7"  300 clear nights  score 69.6
16 observatories · 9 north / 7 south · highest Hanle (4500 m) · top score Mauna Kea
```

## Chart

![grafico](assets/grafico.svg)

## Run it

```console
./bin/ara1484 serve        # http://127.0.0.1:14840
make check             # tests + demo + chart diff
```

The web interface is fully trilingual (English by default, Português, Español) with a visible selector and saved preference.

## JSON API (127.0.0.1 only)

- `GET /api/health` → `{"ok":true,"agente":"ara1484","porta":14840}`
- `GET /api/demo` → full atlas ranked by site score + statistics (JSON)
- `POST /api/filter` → body `{"hemisphere":"S","query":"chile","min_altitude":2000}`

## Tests

Tests cover the core logic and the trilingual interface (EN/PT/ES dictionaries with identical keys, language selector, and the three linked READMEs).

```console
make test
```

## Privacy

Local-first and private: the server binds only to `127.0.0.1:14840`, no external network, no CDN, no telemetry, standard library only (Go), zero dependencies. Your data never leaves your machine.

## Honest limits

Catalogue snapshot of 2026-12-18: altitudes are rounded, seeing/clear-night figures are typical published values that vary by season and instrument, and the site score is an educational blend — not an official site-testing result.

## License

MIT © 2026 allyxzs
