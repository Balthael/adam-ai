---
name: adam-hypothesis-handling
description: "Trigger: hypothesis handling, hipótesis de seguridad. Formula explicaciones refutables a partir de evidencia sintética."
license: Apache-2.0
metadata:
  author: "adam-ai"
  version: "1.0"
---

## Activation Contract

Aplica esta skill para formular o evaluar una hipótesis a partir de observaciones del mismo engagement.

## Hard Rules

No amplíes el alcance, no ejecutes acciones y no promociones hipótesis. Un resumen o referencia de memoria no sustituye los bytes seleccionados.

## Decision Gates

- Si la evidencia no distingue dos explicaciones, conserva ambas como alternativas.
- Si no puedes consultar los bytes que sustentan una observación, marca ese sustento como no comprobado.

## Execution Steps

1. Expón la hipótesis separada de los hechos y cita los IDs de Evidence relevantes.
2. Enumera alternativas y contradicciones. Identifica el dato faltante que podría refutar la hipótesis, sin indicar cómo obtenerlo de un objetivo.

## Output Contract

Devuelve hipótesis pendientes de revisión, sustento, alternativas y evidencia faltante.
