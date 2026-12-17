<p align="center"><img src="assets/demo.gif" alt="ARA 1100 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1100 logo" width="120"></p>

# ARA 1100 — Companheiro de Sono Saudável

**Registro noturno índigo e tranquilo: duração, qualidade e consistência — com dicas gerais gentis.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1100/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1100 (família ARA 11xx — pessoas, cuidado & bem-estar) acompanha rotinas e cuidados de sono saudável: dormir/acordar (virada da meia-noite tratada), duração, qualidade autoavaliada, despertares, telas à noite e cafeína. Resume duração média, consistência, médias de dormir/acordar, dívida de sono vs meta e dicas gerais de higiene do sono.

- Registro com barras de duração e nota por noite; adicione uma noite na página
- Consistência pela regularidade do horário; dívida de sono vs meta (padrão 8 h)
- Dicas gerais pela sua rotina (sono curto, irregularidade, telas, cafeína, despertares)
- Trilíngue EN (padrão) / PT / ES com preferência salva; CLI + API JSON local; demo offline determinística; gráfico SVG do próprio código

## Interface

![ARA 1100](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Rodar localmente

Sem dependências externas. Só biblioteca padrão.

```bash
./bin/ara1100 demo
./bin/ara1100 analyze exemplo/sono.json
./bin/ara1100 grafico assets/grafico.svg
./bin/ara1100 serve   # http://127.0.0.1:11000
make check
```

## Demo determinística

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

## Exemplo de entrada

Veja [`exemplo/`](exemplo/) — dados fictícios e fixos (data de referência 2026-12-17), totalmente offline.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1100","porta":11000}` |
| GET | `/api/demo` | deterministic demo week summary |
| POST | `/api/analyze` | analyze `{"entries":[...],"target_h":8}` |

## Testes

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidade

Roda só em `127.0.0.1:11000`, offline, sem telemetria, CDN ou nuvem. Seu registro nunca sai da máquina. Interface trilíngue (EN padrão, PT, ES), preferência em `localStorage`.

## Limites honestos

**Ressalva de saúde:** registro geral de bem-estar, **não é orientação médica**. Não diagnostica nem trata distúrbios do sono (insônia, apneia) e **não substitui um profissional de saúde**. Notas/dicas ilustrativas, do que você digita. Ronco forte, pausas respiratórias ou sonolência excessiva: procure um médico.

## Licença

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
