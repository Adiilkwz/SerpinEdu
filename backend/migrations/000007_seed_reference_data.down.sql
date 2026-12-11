-- Removes the rows added by the up migration. Roles cannot be removed while users
-- refer to them; roll back all migrations in that case (make migrate-down-all).

DELETE FROM gamification_settings
WHERE leaderboard_time_zone = 'Asia/Almaty' AND created_by IS NULL;

DELETE FROM level_thresholds WHERE level BETWEEN 1 AND 20;

DELETE FROM xp_rules
WHERE activity_type IN ('lesson_completed', 'test_passed', 'course_completed');

DELETE FROM roles WHERE code IN ('student', 'author', 'administrator');