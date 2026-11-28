# Agent Note: Cave Run WebAssembly size budget

Status: implemented

## Problem

The size workflow measured only a four-package probe, while the Cave Run web build was already produced by the examples workflow without a size limit. The probe budget note also described an older baseline, so its headroom did not reflect the current build. The checker’s gzip measurement is computed from the executable bytes, so it differs from the precompressed `.wasm.gz` file emitted by the web packager.

## Decision

Keep the probe gate and refresh its baseline and 5% headroom. Add separate budget files for the Cave Run WebAssembly binary and Android AAB, with quality workflow jobs that build the real example and check each artifact with `game size`. Document both budgets and the Depot runners in English and Chinese.

## Alternatives considered

- Replace the probe gate with Cave Run only. The probe remains a fast signal for package-level changes, so removing it would lose a useful small build check.
- Measure the release ZIP as one archive. The existing WebAssembly checker reports raw and gzip sizes for the executable, which keeps the Cave Run gate comparable to the probe and avoids counting generated metadata twice.

## Consequences

CI now spends additional Web and Android builds for Cave Run and fails when either executable or archive exceeds its reviewed budget. A future change to Cave Run's assets or dependencies must update the budget through review after a fresh measurement.
