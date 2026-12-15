-- +goose Up
-- Radio stations were settled as having no image before their logos could be looked up, and
-- podcast channel covers were queued but never processed. Clear both so they are tried again.
DELETE FROM item_artwork WHERE item_kind IN ('ra', 'pc') AND hash = '';
DELETE FROM artwork_queue WHERE item_kind = 'pc';

-- +goose Down
SELECT 1;
