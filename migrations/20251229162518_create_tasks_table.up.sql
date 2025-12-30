create table if not exists tasks (
                                            id serial primary key,
                                            title text not null,
                                            description text unique not null,
                                            created_at timestamp not null default now(),
    updated_at timestamp,
    deleted_at timestamp
    );