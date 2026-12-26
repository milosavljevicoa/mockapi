# Domain Modeling Config

- **Docs root:** `docs/`
- **Glossary:** `docs/glossary.md`
- **Business docs:** `docs/<concept>.md`, one per concept, lifecycle or process

## Decision tree

1. Is it the meaning of a canonical term? → `docs/glossary.md`
2. Is it a business rule, lifecycle or process? → `docs/<concept>.md`. Create the file when its first fact is resolved.
3. Is it a technical decision with trade-offs? → `spec/adr/ADR-NNN-<title>.md`
4. Is it a work plan for a change? → `specs/<change>/`

Docs under `docs/` describe what the product does, never how the code does it.
