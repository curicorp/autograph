package database

import (
	"backend/types"
	"context"
	"database/sql"

	"embed"
	"fmt"
	"io"

	"log"
	"log/slog"
	"net/http"
	"os"
	"sync"

	sqlite3 "github.com/mattn/go-sqlite3"
	goose "github.com/pressly/goose/v3"
)

var (
	db    *sql.DB
	mutex *sync.Mutex
	once  sync.Once
	err   error
)

//go:embed migrations/*.sql
var embedMigrations embed.FS

const desiredVersion = 3

func Instance() *types.DatabaseWithLock {
	once.Do(func() {

		mutex = &sync.Mutex{}

		// Foreign key constraints are enforced per connection: https://sqlite.org/forum/forumpost/f99d13712f
		db, err = sql.Open("sqlite3", "./sqlite/database.db?_txlock=immediate&_foreign_keys=on")

		if err != nil {
			panic(err)
		}

		_, err = db.Exec("PRAGMA journal_mode=WAL;")

		if err != nil {
			slog.Error("Failed to Exec PRAGMA journal_mode", slog.String("error", err.Error()))
			panic(err)
		}

		goose.SetBaseFS(embedMigrations)

		err := goose.SetDialect("sqlite3")

		if err != nil {
			log.Fatal(err)
		}

		currentVersion, err := goose.GetDBVersion(db)

		if err != nil {
			log.Fatal("Unable to retrieve the db migration version from the db", err)
		}

		desiredVersionInt64 := int64(desiredVersion)

		if currentVersion < desiredVersionInt64 {
			slog.Info("Database version is 0, running migrations")
			if err := goose.Up(db, "migrations"); err != nil {
				log.Fatal(err)
			}
		} else if currentVersion > desiredVersionInt64 {
			log.Fatal("This db was created with migrations that this binary does not have available. Shutting down")
		} else {
			slog.Info("Db matches desired version. Skipping migrations", slog.Int("desired_version", desiredVersion))
		}

	})
	return &types.DatabaseWithLock{
		DB:    db,
		Mutex: mutex,
	}
}

func Export(ctx context.Context, w http.ResponseWriter) (err error) {

	tmpDir, err := os.MkdirTemp("", "export_*")

	defer func() {
		// TODO: If we have an err assigned before the defer call, this will overwrite it. Not sure if I like this.....
		err = os.RemoveAll(tmpDir)
	}()

	if err != nil {
		return err
	}

	dstPath := fmt.Sprintf("%v/%v", tmpDir, "database.db")

	dstDB, err := sql.Open("sqlite3", fmt.Sprintf("%v?_txlock=immediate&_foreign_keys=on", dstPath))

	if err != nil {
		return err
	}

	dstConn, err := dstDB.Conn(ctx)

	if err != nil {
		return err
	}

	srcConn, err := Instance().Conn(ctx)

	if err != nil {
		return err
	}

	defer srcConn.Close()

	err = srcConn.Raw(func(src any) error {
		srcSQLiteConn, ok := src.(*sqlite3.SQLiteConn)
		if !ok {
			return fmt.Errorf("source is not sqlite conn")
		}

		return dstConn.Raw(func(dst any) error {
			dstSQLiteConn, ok := dst.(*sqlite3.SQLiteConn)

			if !ok {
				return fmt.Errorf("dest is not sqlite conn")
			}

			backup, err := dstSQLiteConn.Backup("main", srcSQLiteConn, "main")
			if err != nil {
				return err
			}
			defer backup.Finish()

			// copies the entire source db to the destination
			_, err = backup.Step(-1)
			return err
		})
	})

	if err != nil {
		return err
	}

	// wipe secure data, build logs and TODO: secret env vars????
	_, err = dstDB.Exec(`
		PRAGMA secure_delete = ON;
		UPDATE global_settings SET github_token = '';
		DELETE FROM builds;
		VACUUM;
	`)

	if err != nil {
		return err
	}

	if err := dstConn.Close(); err != nil {
		return err
	}

	if err := dstDB.Close(); err != nil {
		return err
	}

	filePointer, err := os.Open(dstPath)

	if err != nil {
		return err
	}

	_, err = io.Copy(w, filePointer)

	if err != nil {
		return err
	}

	return nil
}
