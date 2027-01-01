-- Preserve the previously selected record, never retain an inactive stack.
-- Equal legacy timestamps are resolved deterministically by the original id.
CREATE TABLE plugins_next (
    argv0        TEXT PRIMARY KEY NOT NULL,
    module       TEXT NOT NULL,
    version      TEXT NOT NULL,
    contract     TEXT NOT NULL,
    binary_path  TEXT NOT NULL,
    installed_at INTEGER NOT NULL
);
INSERT INTO plugins_next (argv0, module, version, contract, binary_path, installed_at)
SELECT argv0, module, version, contract, binary_path, installed_at
FROM (
    SELECT *, ROW_NUMBER() OVER (PARTITION BY argv0 ORDER BY installed_at DESC, id ASC) AS position
    FROM plugins
)
WHERE position = 1;
DROP TABLE plugins;
ALTER TABLE plugins_next RENAME TO plugins;
