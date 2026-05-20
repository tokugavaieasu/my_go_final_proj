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
    title VARCHAR(128) NOT NULL,
    comment TEXT NOT NULL DEFAULT "",
    repeat VARCHAR(128) NOT NULL DEFAULT ""
);

CREATE INDEX IF NOT EXISTS idx_scheduler_date ON scheduler(date);
`


func Init(dbFile string) error {
	_, err := os.Stat(dbFile)
	needInit := os.IsNotExist(err)
	DB, err = sql.Open("sqlite", dbFile)
	if err != nil {
		return err
	}
	if needInit {
		_, err = DB.Exec(schema)
		if err != nil {
			return err
		}
	}
	return nil
}