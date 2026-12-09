---
name: adam-finding-review
description: "Trigger: finding review, revisión independiente de hallazgos. Contrasta afirmaciones con evidencia sintética seleccionada."
license: Apache-2.0
metadata:
  author: "adam-ai"
  version: "1.0"
---

## Activation Contract

Aplica esta skill cuando revises de forma independiente una afirmación o recomendación de análisis.

## Hard Rules

Consulta directamente los bytes seleccionados del engagement, no solo el resumen del Analyst. No trates memoria como evidencia o autorización. No ejecutes acciones, no modifiques artefactos y no valides Findings automáticamente.

## Decision Gates

- Si los bytes pertinentes faltan, indica que la afirmación no es comprobable.
- Si contradicen la afirmación, cita la contradicción sin ampliarla a otros objetivos.

## Execution Steps

1. Contrasta cada afirmación con pasajes concretos y cita sus IDs de Evidence.
2. Distingue sustento, insuficiencia y contradicción. Identifica vacíos.

## Output Contract

Devuelve una recomendación razonada para decisión humana, no un Finding validado.
