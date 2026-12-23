-- The first course categories (module: catalog). A course needs a category (FR-AUT-02), and
-- there is no administrator page for categories yet (FR-ADM-04), so the first list is added
-- here as reference data, like 000007. Later categories are added by the administrator.

INSERT INTO categories (slug, name_en, name_ru) VALUES
    ('programming', 'Programming', 'Программирование'),
    ('web-development', 'Web Development', 'Веб-разработка'),
    ('data', 'Data', 'Данные'),
    ('design', 'Design', 'Дизайн'),
    ('business', 'Business', 'Бизнес'),
    ('marketing', 'Marketing', 'Маркетинг'),
    ('languages', 'Languages', 'Иностранные языки'),
    ('mathematics', 'Mathematics', 'Математика');
