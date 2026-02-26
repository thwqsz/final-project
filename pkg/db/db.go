package db

import (
	"database/sql"
	"os"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

const schema = `
		CREATE TABLE IF NOT EXISTS scheduler (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			date CHAR(8) NOT NULL DEFAULT "",
			title VARCHAR(255) NOT NULL DEFAULT "",
			comment TEXT NOT NULL DEFAULT "",
			repeat VARCHAR(128) NOT NULL DEFAULT ""
			);
		CREATE INDEX IF NOT EXISTS idx_scheduler_date ON scheduler(date);
		`

func dbAddr() string {
	defaultAdr := "scheduler.db"

	if env := os.Getenv("TODO_DBFILE"); env != "" {
		return env
	}

	return defaultAdr
}

func Close() error {
	if DB == nil {
		return nil
	}
	return DB.Close()
}

func Initdb() error {
	var err error
	var install bool
	addrDB := dbAddr()
	_, installErr := os.Stat(addrDB)
	if os.IsNotExist(installErr) {
		install = true
	} else if installErr == nil {
		install = false
	} else {
		return installErr
	}

	DB, err = sql.Open("sqlite", addrDB)
	if err != nil {
		return err
	}
	err = DB.Ping()
	if err != nil {
		return err
	}
	if install {
		_, err = DB.Exec(schema)
		if err != nil {
			return err
		}
	}
	return nil
}
