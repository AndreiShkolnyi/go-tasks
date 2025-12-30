create table if not exists users (
    id serial primary key,
    name text not null,
    email text unique not null,
    password text not null,
    created_at timestamp not null default now()
)