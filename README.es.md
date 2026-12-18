# ARA 1484 — Ground Observatories Atlas

[English](README.md) · [Português](README.pt-BR.md) · **Español**

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1484 logo">

> Dieciséis cúpulas en la montaña, ordenadas por el cielo que guardan.

## Qué hace

Un atlas local de 16 grandes observatorios terrestres — Mauna Kea, Paranal, Roque de los Muchachos, Hanle y más — bajo una silueta de cúpulas en la montaña, filtrable por hemisferio, país y altitud, con nota transparente del sitio que combina noches despejadas, altitud y seeing. Destacados en inglés, portugués y español.

![print](assets/print.png)

## Demo offline determinista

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

## Gráfico

![grafico](assets/grafico.svg)

## Cómo ejecutarlo

```console
./bin/ara1484 serve        # http://127.0.0.1:14840
make check             # tests + demo + chart diff
```

The web interface is fully trilingual (English by default, Português, Español) with a visible selector and saved preference.

## API JSON (solo 127.0.0.1)

- `GET /api/health` → `{"ok":true,"agente":"ara1484","porta":14840}`
- `GET /api/demo` → full atlas ranked by site score + statistics (JSON)
- `POST /api/filter` → body `{"hemisphere":"S","query":"chile","min_altitude":2000}`

## Pruebas

Las pruebas cubren el núcleo y la interfaz trilingüe (diccionarios EN/PT/ES con las mismas claves, selector de idioma y los tres README enlazados).

```console
make test
```

## Privacidad

Local y privado: el servidor escucha solo en `127.0.0.1:14840`, sin red externa, sin CDN, sin telemetría, solo biblioteca estándar (Go), cero dependencias. Tus datos nunca salen de tu máquina.

## Límites honestos

Catálogo del 2026-12-18: altitudes redondeadas, seeing/noches despejadas son valores típicos publicados que varían por estación e instrumento, y la nota del sitio es una mezcla educativa — no es un resultado oficial de prueba de sitio.

## Licencia

MIT © 2026 allyxzs
