# ARA 1304 · Taller de Historia Local

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="190" alt="ARA 1304 logo">

> Crea proyectos inspirados en la historia local, en un banco de trabajo real.

Parte de la familia ARA (13xx · Cultura, Memoria y Futuro). ARA 1304 · Ateliê de História Local — cria projetos inspirados em história local (família ARA 13xx)

## Qué hace

Convierte una idea de historia local en un plan de taller: horas por fase (investigación, prototipo, construcción, exposición), coste y cuota local de materiales, nota de viabilidad frente a presupuesto/horas/habilidades y una lista de ética — consentimiento, permisos, crédito y cuidado de originales.

La interfaz (oscura, única de este agente):

![print](assets/print.png)

## Demo (sin conexión, ficticia, determinista)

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

Gráfico generado por la propia herramienta (comando `grafico`, determinista byte a byte):

![grafico](assets/grafico.svg)

## Cómo ejecutarlo

Solo necesita la toolchain estándar indicada en el Makefile. Después:

```console
make check
./bin/ara1304 demo
./bin/ara1304 design exemplo/projeto.json
./bin/ara1304 serve   # http://127.0.0.1:13040
```

Go 1.22+, standard library only.

## API local

| Endpoint | Descripción |
|---|---|
| `GET /api/health` | Salud del servicio → `{"ok":true,"agente":"ara1304","porta":13040}` |
| `GET /api/demo` | Entrada + resultado de la demo |
| `POST /api/design` | Ejecuta el análisis principal con tu JSON |

## Pruebas

```console
go vet ./... && go test ./... -count=1
```

Cubre el núcleo, la página trilingüe (mismas claves i18n en EN/PT/ES, selector, preferencia guardada, inglés por defecto) y estos tres README.

## Privacidad

Local y privado por diseño: el servidor escucha solo en `127.0.0.1:13040`, usa solo la biblioteca estándar (cero dependencias), sin cuenta, sin telemetría, sin red externa, sin CDN. Tus datos nunca salen de esta máquina.

## Límites honestos

Límites honestos: costes y horas son estimaciones de planificación a partir de tus números, no presupuestos. Pide siempre consentimiento a quienes ceden historias o imágenes, permiso para sitios protegidos y acredita las fuentes. El proyecto de la demo es ficticio.

## Licencia

MIT © 2026 allyxzs. Ver [LICENSE](LICENSE).
