-- courses and lessons refer to each other, so the preview link is removed first.
ALTER TABLE IF EXISTS courses DROP CONSTRAINT IF EXISTS courses_preview_lesson_id_fkey;

DROP TABLE IF EXISTS attachments;
DROP TABLE IF EXISTS lessons;
DROP TABLE IF EXISTS course_modules;
DROP TABLE IF EXISTS courses;
