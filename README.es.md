<p align="center"><img src="assets/demo.gif" alt="ARA 1100 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1100 logo" width="120"></p>

# ARA 1100 — Compañero de Sueño Saludable

**Registro nocturno índigo y tranquilo: duración, calidad y consistencia — con consejos generales amables.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1100/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1100 (familia ARA 11xx — personas, cuidado y bienestar) acompaña rutinas y cuidados de sueño saludable: dormir/despertar (cruce de medianoche), duración, calidad autoevaluada, despertares, pantallas nocturnas y cafeína. Resume duración media, consistencia, medias de dormir/despertar, deuda de sueño vs meta y consejos generales de higiene del sueño.

- Registro con barras de duración y nota por noche; añade una noche en la página
- Consistencia por regularidad del horario; deuda de sueño vs meta (predeterminada 8 h)
- Consejos generales según tu rutina (sueño corto, irregularidad, pantallas, cafeína, despertares)
- Trilingüe EN (predeterminado) / PT / ES con preferencia guardada; CLI + API JSON local; demo determinista sin conexión; gráfico SVG del propio código

## Interfaz

![ARA 1100](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Ejecutar localmente

Sin dependencias externas. Solo biblioteca estándar.

```bash
./bin/ara1100 demo
./bin/ara1100 analyze exemplo/sono.json
./bin/ara1100 grafico assets/grafico.svg
./bin/ara1100 serve   # http://127.0.0.1:11000
make check
```

## Demo determinista

```text
ARA 1100 — Healthy Sleep Companion (demo, 2026-12-17)
- 2026-12-10  23:20 -> 06:50   7.50 h  quality 4/5  awakenings 1  score 72.5
- 2026-12-11  23:45 -> 06:40   6.92 h  quality 3/5  awakenings 2  score 53.8
- 2026-12-12  00:40 -> 07:30   6.83 h  quality 3/5  awakenings 2  score 52.5
- 2026-12-13  23:10 -> 06:55   7.75 h  quality 4/5  awakenings 0  score 78.8
- 2026-12-14  23:05 -> 07:05   8.00 h  quality 5/5  awakenings 0  score 90.0
- 2026-12-15  23:55 -> 06:45   6.83 h  quality 3/5  awakenings 3  score 50.0
- 2026-12-16  23:15 -> 07:00   7.75 h  quality 4/5  awakenings 1  score 76.3
avg 7.37 h · quality 3.71/5 · consistency 73.9/100 · bed 23:36 wake 06:58 · debt 4.42 h vs 8 h target · tips [tip_short tip_caffeine tip_awakenings]
```

## Ejemplo de entrada

Mira [`exemplo/`](exemplo/) — datos ficticios y fijos (fecha de referencia 2026-12-17), totalmente sin conexión.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1100","porta":11000}` |
| GET | `/api/demo` | deterministic demo week summary |
| POST | `/api/analyze` | analyze `{"entries":[...],"target_h":8}` |

## Pruebas

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidad

Corre solo en `127.0.0.1:11000`, sin conexión, telemetría, CDN ni nube. Tu registro nunca sale de tu máquina. Interfaz trilingüe (EN predeterminado, PT, ES), preferencia en `localStorage`.

## Límites honestos

**Nota de salud:** registro general de bienestar, **no es consejo médico**. No diagnostica ni trata trastornos del sueño (insomnio, apnea) y **no sustituye a un profesional de salud**. Notas/consejos ilustrativos, de lo que escribes. Ronquidos fuertes, pausas respiratorias o somnolencia excesiva: consulta a un médico.

## Licencia

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
