# Upstream integration boundary

Chronos does not embed or modify the supplied upstream codebases.

## Target-language conversion policy

When an upstream project supplies a useful feature or API in C#, Java, Ruby, or another non-target language, Chronos will implement an equivalent contract in Go, TypeScript/JavaScript, or Python from public behaviour and documentation. Source code is never translated line-for-line, copied, embedded, or executed. The implementation needs independent tests that demonstrate the expected input/output behaviour before it becomes a supported Chronos capability.

- **Zametek.ProjectPlan:** use public documentation and black-box plan fixtures to specify compatible scheduling behaviour. If a future deployment invokes its `zpp` HTTP service, it will be an optional integration process with a versioned adapter—not a bundled C# dependency.
- **ProjectLibre:** use only for behavioural and file-compatibility research. Its CPAL obligations prohibit casual source reuse.
- **OpenProject:** use as a product and integration reference. GPLv3 implementation code must not enter this repository unless Chronos is deliberately relicensed under compatible terms.

Every integration proposal must document its protocol, pinned version, security model, failure behaviour, and licence review in `LICENSES/THIRD_PARTY.md`.
