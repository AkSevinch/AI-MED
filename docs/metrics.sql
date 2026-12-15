-- G-1 / G-2: метрики по analytics_events (без медицинских значений).

-- G-1. Доля пользователей, которые после первой загрузки документа
-- дошли до сводки в течение 7 дней.
WITH uploaded AS (
    SELECT user_id, MIN(created_at) AS first_upload
    FROM analytics_events
    WHERE name = 'document_uploaded' AND user_id IS NOT NULL
    GROUP BY user_id
), funnel AS (
    SELECT u.user_id,
           EXISTS (
               SELECT 1 FROM analytics_events e
               WHERE e.user_id = u.user_id
                 AND e.name = 'summary_viewed'
                 AND e.created_at BETWEEN u.first_upload AND u.first_upload + INTERVAL '7 days'
           ) AS reached_summary
    FROM uploaded u
)
SELECT COUNT(*) AS uploaders,
       COUNT(*) FILTER (WHERE reached_summary) AS reached_summary,
       ROUND(100.0 * COUNT(*) FILTER (WHERE reached_summary) / NULLIF(COUNT(*), 0), 1) AS pct
FROM funnel;

-- G-2. Возврат на 4-й неделе: пользователи с первой загрузкой,
-- у которых есть загрузка или просмотр сводки на 21–28 день.
WITH first_upload AS (
    SELECT user_id, MIN(created_at) AS first_at
    FROM analytics_events
    WHERE name = 'document_uploaded' AND user_id IS NOT NULL
    GROUP BY user_id
), week4 AS (
    SELECT f.user_id,
           EXISTS (
               SELECT 1 FROM analytics_events e
               WHERE e.user_id = f.user_id
                 AND e.name IN ('document_uploaded', 'summary_viewed')
                 AND e.created_at >= f.first_at + INTERVAL '21 days'
                 AND e.created_at <  f.first_at + INTERVAL '28 days'
           ) AS returned
    FROM first_upload f
)
SELECT COUNT(*) AS cohort,
       COUNT(*) FILTER (WHERE returned) AS returned_week4,
       ROUND(100.0 * COUNT(*) FILTER (WHERE returned) / NULLIF(COUNT(*), 0), 1) AS pct
FROM week4;

-- Дополнительно: доля подтверждённых показателей после распознавания.
SELECT date_trunc('week', created_at) AS week,
       COUNT(*) FILTER (WHERE name = 'indicators_confirmed') AS confirm_events
FROM analytics_events
WHERE name IN ('indicators_confirmed')
GROUP BY 1
ORDER BY 1 DESC;
