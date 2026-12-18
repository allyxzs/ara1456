<p align="center"><img src="assets/demo.gif" alt="Demo de ARA 1456" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="Logo de ARA 1456" width="120"></p>

# ARA 1456 — Explorador de la Nube de Oort

**Aleja el zoom del Sistema Solar en una esfera logarítmica — de la Tierra a la cáscara de cometas a 100.000 AU, solo en tu máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1456/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1456 explora la escala de la nube de Oort y de dónde vienen los cometas. Dada una distancia en AU, la convierte a kilómetros y años luz, calcula el tiempo de viaje de la luz y a velocidades de referencia (Voyager ≈17 km/s, Parker Solar Probe ≈192 km/s, luz), clasifica la zona — planetas, cinturón de Kuiper, disco disperso, nube de Hills / Oort interna (~2.000–20.000 AU), Oort externa (hasta ~100.000 AU) o más allá — y la ubica en escala logarítmica de la Tierra (1 AU) a Próxima Centauri (268.000 AU). Hitos fijos: Neptuno 30 AU, heliopausa ~120 AU, afelio de Sedna ~937 AU, Oort interna desde ~2.000 AU, Oort externa hasta ~100.000 AU, Próxima 268.000 AU.

- Zoom en la esfera vasta: deslizador logarítmico sobre anillos concéntricos de zonas, con marcador viajero
- Lecturas grandes: km, años luz, tiempo de la luz, años Voyager/Parker, hito más cercano
- Píldoras de hitos y entrada libre en AU; lectura del reservorio de cometas por zona
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG generado por el propio código

## Interfaz

![ARA 1456](assets/print.png)

## Gráfico generado por el propio código

![gráfico](assets/grafico.svg)

## Cómo ejecutar

Sin dependencias externas. Solo biblioteca estándar de Go.

```bash
./bin/ara1456 demo
./bin/ara1456 explore exemplo/escalas.json
./bin/ara1456 explore 50000
./bin/ara1456 grafico assets/grafico.svg
./bin/ara1456 serve   # http://127.0.0.1:14560
make check
```

La CLI acepta `--lang en|pt|es` (inglés por defecto).

## Demo determinista

```text
ARA 1456 — Explorador de la Nube de Oort (demo, 2026-12-18)
Earth                           1 AU  planetas                  1.496e+08 km    0.000016 ly  light     499.00 s  Voyager       0.28 yr  Parker      0.02 yr  log 0.000
Neptune                        30 AU  cinturón de Kuiper        4.488e+09 km    0.000474 ly  light   14970.14 s  Voyager       8.37 yr  Parker      0.74 yr  log 0.272
Outer Oort edge           100,000 AU  Oort externa              1.496e+13 km    1.581251 ly  light 49900478.38 s  Voyager   27885.12 yr  Parker   2469.00 yr  log 0.921
ejemplo 50.000 AU:       50,000 AU  Oort externa                 7.48e+12 km    0.790625 ly  light 24950239.19 s  Voyager   13942.56 yr  Parker   1234.50 yr  log 0.866
```

## Ejemplo de entrada

Ver [`exemplo/escalas.json`](exemplo/escalas.json) — distancias fijas de los hitos, totalmente sin conexión.

## API local

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1456","porta":14560}` |
| GET | `/api/demo` | hitos explorados + ejemplo de 50.000 AU |
| POST | `/api/explore` | explorar `{"au": 50000}` |

## Pruebas

```bash
make test
make check   # pruebas + diff del gráfico byte a byte + demo + ejemplo
```

## Privacidad

Funciona solo en `127.0.0.1:14560`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN predeterminado, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Explorador de escala con fronteras aproximadas de libro de texto (Hills ~2.000–20.000 AU, Oort externa hasta ~100.000 AU, heliopausa ~120 AU, afelio de Sedna ~937 AU) y velocidades de referencia constantes. **No** es una efeméride, no modela gravedad, mecánica orbital ni trayectorias reales de cometas, y los bordes de las zonas en la naturaleza son difusos, no muros.

## Licencia

MIT © 2026 allyxzs. Ver [LICENSE](LICENSE).
