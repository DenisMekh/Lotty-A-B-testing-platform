INSERT INTO event_types (name, display_name, description, required_fields, field_validations, requires_exposure, is_exposure)
VALUES
    ('exposure', 'Экспозиция', 'Событие показа варианта пользователю', '[]', '{}', false, true),
    ('conversion', 'Конверсия', 'Целевое действие пользователя', '[]', '{}', true, false),
    ('error', 'Ошибка', 'Ошибка при отображении', '[]', '{}', false, false),
    ('latency', 'Латентность', 'Время ответа в мс', '["value"]', '{"value": {"type": "number"}}', false, false)
ON CONFLICT (name) DO NOTHING;
