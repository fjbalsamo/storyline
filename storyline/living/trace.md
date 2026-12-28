# Trace

### AC-3.1: The count says what it counts

`storyline trace` ends each story with `N/M criteria have tests (trace does not run them)`, where N is the number of criteria that at least one test references. It exits with code 1 when any criterion in scope has no tests.

### AC-3.2: The help explains the check mark

`storyline trace --help` says that trace does not run the tests, and that ✓ means that a criterion has tests, not that they pass or that the criterion is met.

### AC-3.3: The documents say the same

The README and the `AGENTS.md` that `storyline init` generates describe trace as showing which tests reference each criterion. The README also explains what ✓ means.
