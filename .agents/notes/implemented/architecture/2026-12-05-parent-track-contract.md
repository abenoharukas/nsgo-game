# Parent track contract

The cutscene schema reserves `kind: parent` with a track `target` and clip `parent`, `keepWorld`, `pos`, `euler`, and existing `hold` fields. Parsing validates required parent IDs and rejects contradictory keep-world offsets. Runtime scene attachment is intentionally deferred so this schema can land independently.
