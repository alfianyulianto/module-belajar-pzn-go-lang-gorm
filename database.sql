# INFO: Table Sample
create table sample
(
    id   varchar(100) not null,
    name varchar(100) not null,
    primary key (id)
) engine = InnoDB;

describe sample;

select *
from sample;

# INFO: Table User
create table users
(
    id         varchar(100) not null,
    password   varchar(100) not null,
    name       varchar(100) not null,
    created_at timestamp    not null default current_timestamp,
    updated_at timestamp    not null default current_timestamp on update current_timestamp,
    primary key (id)
) engine = InnoDB;

# alter table users
# rename column name to first_name;
#
# alter table users
# add middle_name varchar(100) null after first_name;
#
# alter table users
# add last_name varchar(100) null after middle_name;

describe users;

select *
from users;

show tables;


# INFO: Table Category
create table categories
(
    id          varchar(100) not null,
    name        varchar(100) not null,
    information varchar(100) null,
    created_at  timestamp    not null default current_timestamp,
    updated_at  timestamp    not null default current_timestamp on update current_timestamp,
    primary key (id)
) engine = InnoDB;

# INFO: Table Blog
create table blogs
(
    id         varchar(100) not null,
    name       varchar(100) not null,
    email      varchar(100) not null,
    upvotes    bigint       not null default 0,
    created_at timestamp    not null default current_timestamp,
    updated_at timestamp    not null default current_timestamp on update current_timestamp,
    primary key (id)
) engine = InnoDB;

describe blogs;

# INFO: Table User Log
create table user_logs
(
    id         int auto_increment,
    user_id    varchar(100) not null,
    action     varchar(100) not null,
    created_at timestamp    not null default current_timestamp,
    updated_at timestamp    not null default current_timestamp on update current_timestamp,
    primary key (id)
) engine = InnoDB;

describe user_logs;

select *
from user_logs;

delete
from user_logs;

alter table user_logs
    modify created_at bigint not null;

alter table user_logs
    modify updated_at bigint not null;

describe user_logs;

# INFO: Table Todo
create table todos
(
    id          bigint       not null auto_increment,
    user_id     varchar(100) not null,
    title       varchar(100) not null,
    description text         null,
    created_at  timestamp    not null default current_timestamp,
    updated_at  timestamp    not null default current_timestamp on update current_timestamp,
    deleted_at  timestamp    null,
    primary key (id)
) engine = InnoDB;

describe todos;

select *
from todos;


# INFO: Table Wallet
create table wallets
(
    id         bigint auto_increment,
    user_id    varchar(100) not null,
    balance    bigint       not null,
    created_at timestamp    not null default current_timestamp,
    updated_at timestamp    not null default current_timestamp on update current_timestamp,
    primary key (id),
    foreign key (user_id) references users (id)
) engine = InnoDB;

describe wallets;

select *
from wallets;

# INFO: Table Address
create table addresses
(
    id         bigint       not null auto_increment,
    user_id    varchar(100) not null,
    address    varchar(100) not null,
    created_at timestamp    not null default current_timestamp,
    updated_at timestamp    not null default current_timestamp on update current_timestamp,
    primary key (id),
    foreign key (user_id) references users (id)
) engine = InnoDB;

describe addresses;

select *
from addresses;


# INFO: Table Product
create table products
(
    id         varchar(100) not null,
    name       varchar(100) not null,
    price      bigint       not null,
    created_at timestamp    not null default current_timestamp,
    updated_at timestamp    not null default current_timestamp on update current_timestamp,
    primary key (id)
) engine = InnoDB;

describe products;

select *
from products;

# INFO: Table Pivot User And Product
create table user_like_product
(
    user_id    varchar(100) not null,
    product_id varchar(100) not null,
    primary key (user_id, product_id),
    foreign key (user_id) references users (id),
    foreign key (product_id) references products (id)
) engine = InnoDB;

describe
    user_like_product;

select *
from user_like_product;

describe guest_books;