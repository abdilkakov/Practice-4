create table if not exists users (
    id       serial primary key,
    name     varchar(255) not null,
    email    varchar(255) not null unique,
    age      int          not null default 0,
    role     varchar(50)  not null default 'user'
);

insert into users (name, email, age, role) values ('John Doe', 'john@example.com', 30, 'admin');
