# Fingerprint Schema

Technology fingerprints are JSON objects with metadata and detection patterns.

## Fields

- cats: Category IDs (required)
- website: Official URL (required)
- cookies, headers, html, meta, scriptSrc: Detection patterns
- implies, excludes, requires: Dependencies
