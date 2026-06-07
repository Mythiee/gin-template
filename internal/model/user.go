package model

type User struct {
	Id     int64  `db:"id"`
	Name   string `db:"name"`
	Age    int    `db:"age"`
	Gender int8   `db:"gender"`
}
