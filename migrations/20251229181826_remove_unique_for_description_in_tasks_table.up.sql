-- +migrate NoTransaction

-- 1️⃣ Находим имя уникального ограничения
DO $$
DECLARE
constraint_name text;
BEGIN
SELECT conname INTO constraint_name
FROM pg_constraint
WHERE conrelid = 'tasks'::regclass
      AND contype = 'u'
      AND conkey = ARRAY[
          (SELECT attnum FROM pg_attribute WHERE attrelid = 'tasks'::regclass AND attname = 'description')
      ];

IF constraint_name IS NOT NULL THEN
        EXECUTE format('ALTER TABLE tasks DROP CONSTRAINT %I', constraint_name);
END IF;
END $$;
