-- +goose Up
ALTER TABLE album ADD COLUMN quality_tier varchar NOT NULL DEFAULT '';
ALTER TABLE album ADD COLUMN quality_sample_rate integer NOT NULL DEFAULT 0;
ALTER TABLE album ADD COLUMN quality_bit_depth integer NOT NULL DEFAULT 0;

-- Backfill from existing tracks so no rescan is needed. Mirrors albumQuality() in model/quality.go.
WITH track AS (
    SELECT album_id,
           COALESCE(sample_rate, 0) AS sample_rate,
           COALESCE(bit_depth, 0)   AS bit_depth,
           CASE
               WHEN lower(suffix) IN ('dsf', 'dff') OR COALESCE(bit_depth, 0) = 1 THEN 4
               WHEN lower(suffix) NOT IN ('flac', 'alac', 'ape', 'shn', 'wv', 'wvp', 'tak', 'wav', 'aif', 'aiff', 'm4a')
                   OR COALESCE(bit_depth, 0) <= 0 OR COALESCE(sample_rate, 0) <= 0 THEN 0
               WHEN sample_rate > 48000 THEN 3
               WHEN bit_depth > 16 THEN 2
               ELSE 1
           END AS tier_rank
    FROM media_file
    WHERE NOT missing
),
summary AS (
    SELECT album_id,
           MIN(tier_rank) AS tier_rank,
           MIN(sample_rate) = MAX(sample_rate) AND MIN(bit_depth) = MAX(bit_depth) AS uniform,
           MIN(sample_rate) AS sample_rate,
           MIN(bit_depth) AS bit_depth
    FROM track
    GROUP BY album_id
)
UPDATE album
SET quality_tier        = CASE summary.tier_rank WHEN 4 THEN 'dsd' WHEN 3 THEN 'hires' WHEN 2 THEN '24bit' ELSE 'cd' END,
    quality_sample_rate = CASE WHEN summary.uniform THEN summary.sample_rate ELSE 0 END,
    quality_bit_depth   = CASE WHEN summary.uniform THEN summary.bit_depth ELSE 0 END
FROM summary
WHERE summary.album_id = album.id
  AND summary.tier_rank > 0;

-- +goose Down
ALTER TABLE album DROP COLUMN quality_tier;
ALTER TABLE album DROP COLUMN quality_sample_rate;
ALTER TABLE album DROP COLUMN quality_bit_depth;
