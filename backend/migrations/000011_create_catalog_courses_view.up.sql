-- Read-only view of the catalog (module: catalog). The catalog lists and searches courses
-- that belong to the course module and shows data of other modules (author name, number of
-- students). Architecture section 7 allows read-only views for catalog search, so the
-- catalog reads this view and never writes the tables behind it.

-- FR-CAT-01: only published courses that the administrator has not hidden.
CREATE VIEW catalog_courses AS
SELECT
    c.id,
    c.title,
    c.description,
    c.author_id,
    u.name       AS author_name,
    cat.slug     AS category_slug,
    c.level,
    c.language,
    c.price_cents,
    c.currency,
    c.cover_object_key,
    c.published_at,
    (SELECT count(*) FROM enrollments e WHERE e.course_id = c.id) AS students_count
FROM courses c
JOIN users u        ON u.id = c.author_id
JOIN categories cat ON cat.id = c.category_id
WHERE c.status = 'published'
  AND c.hidden_at IS NULL;
