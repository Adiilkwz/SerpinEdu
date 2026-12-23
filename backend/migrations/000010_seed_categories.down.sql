-- Removes the rows added by the up migration. A category that contains courses cannot be
-- removed (FR-ADM-04); roll back all migrations in that case (make migrate-down-all).

DELETE FROM categories
WHERE slug IN ('programming', 'web-development', 'data', 'design', 'business', 'marketing',
               'languages', 'mathematics');
