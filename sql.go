package main

const (
	CreateUserTargetTableSql = `
	create table if not exists ref_user(
		user_name text,
		user_id bigserial primary key
	)`

	CreateUserContentTableSql = `
	create table if not exists user_content(
		user_id bigint references ref_user(user_id),
		content text,
		content_id bigserial primary key
	)`

	CreateUserQuery = `
	insert into ref_user(user_name) values ($1)
	returning user_id`

	CreateContentQuery = `
	insert into user_content(user_id, content) values ($1, $2)
	returning content_id
	`

	ReadContentById = `
	select content from user_content where content_id = $1
	`

	GetLastLsnOffset         = "SELECT pg_current_wal_lsn() - '0/0'"
	GetLastLsnOffsetFollower = `
		SELECT latest_end_lsn - '0/0' FROM pg_stat_subscription
		limit 1
	`
)
