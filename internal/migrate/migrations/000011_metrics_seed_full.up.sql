-- Дополняем каталог метрик: базовые count-метрики и rate-метрики для отчётов
INSERT INTO metrics (name, display_name, description, aggregation_type, event_type, property_key) VALUES
    ('exposure_count', 'Число показов', 'Количество attributed exposure-событий', 'count', 'exposure', NULL),
    ('conversion_count', 'Число конверсий', 'Количество attributed conversion-событий', 'count', 'conversion', NULL),
    ('conversion_rate', 'Доля конверсий', 'Конверсии / показы', 'rate', 'conversion', NULL)
ON CONFLICT (name) DO NOTHING;

-- Добавляем описание для существующих метрик
UPDATE metrics SET description = 'Ошибки / показы' WHERE name = 'error_rate' AND description IS NULL;
UPDATE metrics SET description = 'Среднее значение value из latency-событий' WHERE name = 'latency_avg' AND description IS NULL;
UPDATE metrics SET description = '95-й перцентиль значения value из latency-событий' WHERE name = 'latency_p95' AND description IS NULL;
