package db

import (
	"errors"
	"fmt"
	_ "github.com/go-sql-driver/mysql"
	"github.com/golang-migrate/migrate/v4"
	"github.com/jmoiron/sqlx"
	"github.com/spf13/viper"
	"go-gin/migration"
)

var SqlxDB *sqlx.DB

func InitDB() {
	// data source name
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8",
		viper.GetString("mysql.username"),
		viper.GetString("mysql.password"),
		viper.GetString("mysql.host"),
		viper.GetInt("mysql.port"),
		viper.GetString("mysql.db"),
	)
	var err error
	SqlxDB, err = sqlx.Connect("mysql", dsn)
	if err != nil {
		panic(err)
	}

	SqlxDB.SetMaxOpenConns(viper.GetInt("mysql.max_conn"))
	SqlxDB.SetMaxIdleConns(viper.GetInt("mysql.max_idle"))
	SqlxDB.SetConnMaxLifetime(viper.GetDuration("mysql.max_lifetime"))

	// 执行数据迁移
	dbURL := fmt.Sprintf("mysql://%s", dsn)
	err = migration.New(dbURL).Up()
	// no change也会返回err，判断是否no change err
	if err != nil && !errors.Is(err, migrate.ErrNoChange) {
		panic(err)
	}
}
