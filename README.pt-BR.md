# ARA 1304 · Ateliê de História Local

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="190" alt="ARA 1304 logo">

> Crie projetos inspirados em história local, numa bancada de verdade.

Parte da família ARA (13xx · Cultura, Memória & Futuro). ARA 1304 · Ateliê de História Local — cria projetos inspirados em história local (família ARA 13xx)

## O que faz

Transforma uma ideia de história local num plano de bancada: horas por fase (pesquisa, protótipo, construção, exposição), custo e parcela local dos materiais, nota de viabilidade contra orçamento/horas/habilidades e um checklist de ética — consentimento, permissões, crédito e cuidado com originais.

A interface (escura, única deste agente):

![print](assets/print.png)

## Demo (offline, fictícia, determinística)

```console
$ ./bin/ara1304 demo
{
  "theme": "River trade memory mural",
  "audience": "school students and market visitors",
  "phases": [
    {
      "name": "research",
      "sharePct": 25,
      "hours": 15,
      "goal": "sources, interviews, permissions"
    },
    {
      "name": "prototype",
      "sharePct": 20,
      "hours": 12,
      "goal": "small model, test with audience"
    },
    {
      "name": "build",
      "sharePct": 35,
      "hours": 21,
      "goal": "make it, document the process"
    },
    {
      "name": "exhibit",
      "sharePct": 20,
      "hours": 12,
      "goal": "install, open, gather feedback"
    }
  ],
  "totalHours": 60,
  "materialsCost": 694,
  "budget": 900,
  "budgetLeft": 206,
  "localMaterialsPct": 65,
  "costPerVisitor": 2.31,
  "missingSkills": [
    "sign writing"
  ],
  "feasibilityScore": 85,
  "checklist": [
    "credit every source by name",
    "keep a process log with dates",
    "written consent from every storyteller",
    "offer interviewees a copy of the result",
    "photo permissions and photographer credit"
  ],
  "warnings": [
    "missing skills: sign writing"
  ]
}
```

Gráfico gerado pela própria ferramenta (comando `grafico`, determinístico byte a byte):

![grafico](assets/grafico.svg)

## Como rodar

Só precisa da toolchain padrão listada no Makefile. Depois:

```console
make check
./bin/ara1304 demo
./bin/ara1304 design exemplo/projeto.json
./bin/ara1304 serve   # http://127.0.0.1:13040
```

Go 1.22+, standard library only.

## API local

| Endpoint | Descrição |
|---|---|
| `GET /api/health` | Saúde do serviço → `{"ok":true,"agente":"ara1304","porta":13040}` |
| `GET /api/demo` | Entrada + resultado da demo |
| `POST /api/design` | Executa a análise principal no seu JSON |

## Testes

```console
go vet ./... && go test ./... -count=1
```

Cobre o núcleo, a página trilíngue (mesmas chaves i18n em EN/PT/ES, seletor, preferência salva, inglês padrão) e estes três READMEs.

## Privacidade

Local e privado por desenho: o servidor escuta só em `127.0.0.1:13040`, usa só a biblioteca padrão (zero dependências), sem conta, sem telemetria, sem rede externa, sem CDN. Seus dados nunca saem desta máquina.

## Limites honestos

Limites honestos: custos e horas são estimativas de planejamento a partir dos números que você fornece, não orçamentos. Sempre peça consentimento de quem cede histórias ou imagens, permissão para locais protegidos e credite as fontes. O projeto da demo é fictício.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
