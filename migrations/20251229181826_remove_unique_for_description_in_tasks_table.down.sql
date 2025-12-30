-- +migrate NoTransaction

ALTER TABLE tasks
    ADD CONSTRAINT tasks_description_key UNIQUE (description);
