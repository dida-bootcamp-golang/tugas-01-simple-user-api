package service

import (
	"errors"
	"strings"

	"simple-user-api/model"
	"simple-user-api/repository"
)

func GetUsers() []model.User {
	return repository.GetAll()
}

func FindUser(name string) (model.User, error) {
	for _, u := range repository.GetAll() {
		if strings.EqualFold(u.Nama, name) {
			return u, nil
		}
	}
	return model.User{}, errors.New("user not found")
}

func CreateUser(user model.User) (model.User, error) {
	if user.Nama == "" {
		return model.User{}, errors.New("nama tidak boleh kosong")
	}
	if user.Email == "" {
		return model.User{}, errors.New("email tidak boleh kosong")
	}
	if user.Status == "" {
		user.Status = "active"
	}
	return repository.Save(user), nil
}
