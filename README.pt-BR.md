# ARA 1484 — Ground Observatories Atlas

[English](README.md) · **Português** · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1484 logo">

> Dezesseis cúpulas na montanha, ordenadas pelo céu que guardam.

## O que faz

Um atlas local de 16 grandes observatórios terrestres — Mauna Kea, Paranal, Roque de los Muchachos, Hanle e mais — sob uma silhueta de cúpulas na montanha, filtrável por hemisfério, país e altitude, com nota transparente do local combinando noites limpas, altitude e seeing. Destaques em inglês, português e espanhol.

![print](assets/print.png)

## Demo offline determinística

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

## Como rodar

```console
./bin/ara1484 serve        # http://127.0.0.1:14840
make check             # tests + demo + chart diff
```

The web interface is fully trilingual (English by default, Português, Español) with a visible selector and saved preference.

## API JSON (só 127.0.0.1)

- `GET /api/health` → `{"ok":true,"agente":"ara1484","porta":14840}`
- `GET /api/demo` → full atlas ranked by site score + statistics (JSON)
- `POST /api/filter` → body `{"hemisphere":"S","query":"chile","min_altitude":2000}`

## Testes

Os testes cobrem o núcleo e a interface trilíngue (dicionários EN/PT/ES com as mesmas chaves, seletor de idioma e os três READMEs linkados).

```console
make test
```

## Privacidade

Local e privado: o servidor escuta só em `127.0.0.1:14840`, sem rede externa, sem CDN, sem telemetria, só biblioteca padrão (Go), zero dependências. Seus dados nunca saem da sua máquina.

## Limites honestos

Catálogo de 2026-12-18: altitudes arredondadas, seeing/noites limpas são valores típicos publicados que variam por estação e instrumento, e a nota do local é uma mistura educacional — não é resultado oficial de teste de local.

## Licença

MIT © 2026 allyxzs
