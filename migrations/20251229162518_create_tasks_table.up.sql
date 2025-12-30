create table if not exists tasks (
    id serial primary key,
    title text not null,
    description text not null,
    created_at timestamp not null default now(),
    updated_at timestamp,
    deleted_at timestamp,
    user_id int not null
    );