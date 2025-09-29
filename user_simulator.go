package main

import (
	"context"
	"log"
	"math/rand/v2"
	"time"

	"github.com/jackc/pgx/v5"
)

type UserSimulator interface {
	Simulate(ctx context.Context)
}

type userSimulator struct {
	master    *pgx.Conn
	followers []*pgx.Conn
	dbFilter  DBFilter
}

func NewUserSimulator(dbFilter DBFilter, master *pgx.Conn, followers []*pgx.Conn) UserSimulator {
	return &userSimulator{
		master:    master,
		followers: followers,
		dbFilter:  dbFilter,
	}
}

func (sim *userSimulator) Simulate(ctx context.Context) {
	username := generateUser()
	userId, err := createUser(ctx, sim.master, username)
	if err != nil {
		log.Fatal(err)
	}

	ticker := time.NewTicker(50 * time.Millisecond)

simulatorLoop:
	for {
		select {
		case <-ctx.Done():
			break simulatorLoop
		case <-ticker.C:
			sim.runOneSimulation(ctx, userId)
		}
	}
}

func (sim *userSimulator) runOneSimulation(ctx context.Context, userId uint64) {
	content := generateContent()
	contentId, err := createNewContent(ctx, sim.master, userId, content)
	if err != nil {
		log.Println(err)
		return
	}

	lsn, err := getLastLsn(ctx, sim.master)
	if err != nil {
		log.Println(err)
		return
	}

	syncedDBCandidates, err := sim.fetchSyncedDBsForUser(ctx, lsn)
	if err != nil {
		log.Println(err)
		return
	}

	syncedDB := sim.chooseSyncedDB(ctx, syncedDBCandidates)
	log.Println("Fetching via ", syncedDB.Config().ConnString())

	syncedContent, err := getContentById(ctx, syncedDB, contentId)
	if err != nil {
		log.Println(err)
		return
	}

	if content != syncedContent {
		log.Printf("ERROR Inserted (%d): %s vs Got: %s\n", contentId, content, syncedContent)
		return
	}
}

func (sim *userSimulator) chooseSyncedDB(ctx context.Context, syncedDB []*pgx.Conn) *pgx.Conn {
	return syncedDB[rand.IntN(len(syncedDB))]
}

func (sim *userSimulator) fetchSyncedDBsForUser(ctx context.Context, lsn uint64) ([]*pgx.Conn, error) {
	for {
		syncedDB, err := sim.dbFilter.Filter(ctx, lsn, sim.followers)
		if err != nil {
			return nil, err
		}

		if len(syncedDB) == 0 {
			time.Sleep(50 * time.Millisecond)
			continue
		}

		return syncedDB, nil
	}
}
