<p align="center"><img src="assets/demo.gif" alt="Demo do ARA 1456" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="Logo do ARA 1456" width="120"></p>

# ARA 1456 — Explorador da Nuvem de Oort

**Afaste o zoom do Sistema Solar numa esfera logarítmica — da Terra à casca de cometas a 100.000 AU, só na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1456/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1456 explora a escala da nuvem de Oort e de onde vêm os cometas. Dada uma distância em AU, converte para quilômetros e anos-luz, calcula o tempo de viagem da luz e a velocidades de referência (Voyager ≈17 km/s, Parker Solar Probe ≈192 km/s, luz), classifica a zona — planetas, cinturão de Kuiper, disco espalhado, nuvem de Hills / Oort interna (~2.000–20.000 AU), Oort externa (até ~100.000 AU) ou além — e posiciona em escala logarítmica da Terra (1 AU) a Proxima Centauri (268.000 AU). Marcos fixos: Netuno 30 AU, heliopausa ~120 AU, afélio de Sedna ~937 AU, Oort interna desde ~2.000 AU, Oort externa até ~100.000 AU, Proxima 268.000 AU.

- Zoom na esfera vasta: slider logarítmico sobre anéis concêntricos de zonas, com marcador viajante
- Leituras grandes: km, anos-luz, tempo da luz, anos Voyager/Parker, marco mais próximo
- Pílulas de marcos e entrada livre em AU; leitura do reservatório de cometas por zona
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline, gráfico SVG gerado pelo próprio código

## Interface

![ARA 1456](assets/print.png)

## Gráfico gerado pelo próprio código

![gráfico](assets/grafico.svg)

## Como rodar

Sem dependências externas. Só biblioteca padrão do Go.

```bash
./bin/ara1456 demo
./bin/ara1456 explore exemplo/escalas.json
./bin/ara1456 explore 50000
./bin/ara1456 grafico assets/grafico.svg
./bin/ara1456 serve   # http://127.0.0.1:14560
make check
```

A CLI aceita `--lang en|pt|es` (inglês por padrão).

## Demo determinística

```text
ARA 1456 — Explorador da Nuvem de Oort (demo, 2026-12-18)
Earth                           1 AU  planetas                  1.496e+08 km    0.000016 ly  light     499.00 s  Voyager       0.28 yr  Parker      0.02 yr  log 0.000
Neptune                        30 AU  cinturão de Kuiper        4.488e+09 km    0.000474 ly  light   14970.14 s  Voyager       8.37 yr  Parker      0.74 yr  log 0.272
Outer Oort edge           100,000 AU  Oort externa              1.496e+13 km    1.581251 ly  light 49900478.38 s  Voyager   27885.12 yr  Parker   2469.00 yr  log 0.921
exemplo 50.000 AU:       50,000 AU  Oort externa                 7.48e+12 km    0.790625 ly  light 24950239.19 s  Voyager   13942.56 yr  Parker   1234.50 yr  log 0.866
```

## Exemplo de entrada

Veja [`exemplo/escalas.json`](exemplo/escalas.json) — distâncias fixas dos marcos, totalmente offline.

## API local

| Método | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1456","porta":14560}` |
| GET | `/api/demo` | marcos explorados + exemplo de 50.000 AU |
| POST | `/api/explore` | explorar `{"au": 50000}` |

## Testes

```bash
make test
make check   # testes + diff do gráfico byte a byte + demo + exemplo
```

## Privacidade

Roda só em `127.0.0.1:14560`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

Explorador de escala com fronteiras aproximadas de livro-texto (Hills ~2.000–20.000 AU, Oort externa até ~100.000 AU, heliopausa ~120 AU, afélio de Sedna ~937 AU) e velocidades de referência constantes. **Não** é uma efeméride, não modela gravidade, mecânica orbital nem trajetórias reais de cometas, e as bordas das zonas na natureza são difusas, não paredes.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
