package service

import (
	"go-gin/internal/config/db"
	"go-gin/internal/model"
)

type UserService struct{}

func (u *UserService) GetById(id int64) (*model.User, error) {
	sqlStr := "select * from test_user where id=?"
	var user model.User
	err := db.SqlxDB.Get(&user, sqlStr, id)
	if err != nil {
		return nil, err
	}

	return &user, nil
}
