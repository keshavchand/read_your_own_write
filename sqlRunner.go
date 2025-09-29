package main

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5"
)

func runSql(ctx context.Context, conn *pgx.Conn, sql string, args ...any) error {
	tx, err := conn.Begin(ctx)
	if err != nil {
		log.Print(err)
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, sql, args...)
	if err != nil {
		log.Print(err)
		return err
	}
	tx.Commit(ctx)
	return nil
}

func runManySql(ctx context.Context, conn *pgx.Conn, sqls []string) error {
	for _, sql := range sqls {
		var err error
		err = runSql(ctx, conn, sql)
		if err != nil {
			return err
		}
	}
	return nil
}

func setupMasterDB(ctx context.Context, conn *pgx.Conn) error {
	sqls := []string{
		CreateUserTargetTableSql,
		CreateUserContentTableSql,
	}
	return runManySql(ctx, conn, sqls)
}

func setupFollowerDB(ctx context.Context, conn *pgx.Conn) error {
	sqls := []string{
		CreateUserTargetTableSql,
		CreateUserContentTableSql,
	}
	return runManySql(ctx, conn, sqls)
}

func createUser(ctx context.Context, conn *pgx.Conn, username string) (uint64, error) {
	tx, err := conn.Begin(ctx)
	if err != nil {
		log.Print(err)
		return 0, err
	}
	defer tx.Rollback(ctx)

	var user_id uint64
	err = tx.QueryRow(ctx, CreateUserQuery, username).Scan(&user_id)
	if err != nil {
		log.Print(err)
		return 0, err
	}
	tx.Commit(ctx)
	return user_id, nil
}

func getLastLsnFollower(ctx context.Context, conn *pgx.Conn) (uint64, error) {
	tx, err := conn.Begin(ctx)
	if err != nil {
		log.Print(err)
		return 0, err
	}
	defer tx.Rollback(ctx)

	var lsn uint64
	err = tx.QueryRow(ctx, GetLastLsnOffsetFollower).Scan(&lsn)
	if err != nil {
		log.Print(err)
		return 0, err
	}
	tx.Commit(ctx)
	return lsn, nil
}

func getLastLsn(ctx context.Context, conn *pgx.Conn) (uint64, error) {
	tx, err := conn.Begin(ctx)
	if err != nil {
		log.Print(err)
		return 0, err
	}
	defer tx.Rollback(ctx)

	var lsn uint64
	err = tx.QueryRow(ctx, GetLastLsnOffset).Scan(&lsn)
	if err != nil {
		log.Print(err)
		return 0, err
	}
	tx.Commit(ctx)
	return lsn, nil
}

func createNewContent(ctx context.Context, conn *pgx.Conn, user_id uint64, content string) (uint64, error) {
	tx, err := conn.Begin(ctx)
	if err != nil {
		log.Print(err)
		return 0, err
	}
	defer tx.Rollback(ctx)

	var content_id uint64
	err = tx.QueryRow(ctx, CreateContentQuery, user_id, content).Scan(&content_id)
	if err != nil {
		log.Print(err)
		return 0, err
	}
	tx.Commit(ctx)
	return content_id, nil
}

func getContentById(ctx context.Context, conn *pgx.Conn, content_id uint64) (string, error) {
	tx, err := conn.Begin(ctx)
	if err != nil {
		log.Print(err)
		return "", err
	}
	defer tx.Rollback(ctx)

	var content string
	err = tx.QueryRow(ctx, ReadContentById, content_id).Scan(&content)
	if err != nil {
		log.Print(err)
		return "", err
	}
	tx.Commit(ctx)
	return content, nil
}
