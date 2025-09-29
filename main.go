package main

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"os"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
)

type Configuration struct {
	Master     string
	Followers  []string
	Simulation struct {
		UserCount uint64 `json:"user_count"`
	}
}

type DBConfig struct {
	masterDB    *pgx.Conn
	followersDB []*pgx.Conn
}

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	config := ReadConfig("config.json")
	ctx := context.Background()
	dbConfig := setupDBConnection(ctx, config)
	filter := NewEagerDbFilter()

	for idx, follower := range dbConfig.followersDB {
		err := setupFollowerDB(ctx, follower)
		if err != nil {
			log.Fatalf("Unable to Setup DB(%s) %s", config.Followers[idx], err)
		}
	}

	err := setupMasterDB(ctx, dbConfig.masterDB)
	if err != nil {
		log.Fatalf("Unable to Setup DB(%s) %s", config.Master, err)
	}

	defer dbConfig.Close(ctx)

	timerCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	var wg sync.WaitGroup
	defer wg.Wait()
	for idx := range config.Simulation.UserCount {
		log.Printf("String %d simulation\n", idx)
		dbConfig := setupDBConnection(ctx, config)
		simulation := NewUserSimulator(filter, dbConfig.masterDB, dbConfig.followersDB)
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer dbConfig.Close(timerCtx)
			simulation.Simulate(timerCtx)
		}()
	}
}

func (db *DBConfig) Close(ctx context.Context) {
	db.masterDB.Close(ctx)
	for _, followersDb := range db.followersDB {
		followersDb.Close(ctx)
	}
}

func setupDBConnection(ctx context.Context, config Configuration) DBConfig {
	dbConfig := DBConfig{}
	dbUrl := config.Master
	conn, err := pgx.Connect(ctx, dbUrl)
	if err != nil {
		log.Fatalf("Unable to connect to %s", dbUrl)
	}
	dbConfig.masterDB = conn

	for _, follower := range config.Followers {
		conn, err := pgx.Connect(ctx, follower)
		if err != nil {
			log.Fatalf("Unable to connect to %s", follower)
		}

		dbConfig.followersDB = append(dbConfig.followersDB, conn)
	}
	return dbConfig
}

func ReadConfig(filename string) Configuration {
	contents, err := os.ReadFile(filename)
	if err != nil {
		log.Fatal(err)
	}

	config := Configuration{}
	err = json.NewDecoder(bytes.NewReader(contents)).Decode(&config)
	if err != nil {
		log.Fatal(err)
	}

	return config
}
