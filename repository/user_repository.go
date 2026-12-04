package repository

import "simple-user-api/model"

// data masih disimpan di memory (slice), belum pakai database
var users = []model.User{
	{ID: 1, Nama: "Budi", Alamat: "Jakarta", Email: "budi@mail.com", Telepon: "081234567890", Gender: "L", Status: "active"},
	{ID: 2, Nama: "Sinta", Alamat: "Bandung", Email: "sinta@mail.com", Telepon: "081298765432", Gender: "P", Status: "active"},
	{ID: 3, Nama: "Andi", Alamat: "Bekasi", Email: "andi@mail.com", Telepon: "085711112222", Gender: "L", Status: "inactive"},
}

func GetAll() []model.User {
	return users
}

func Save(user model.User) model.User {
	user.ID = len(users) + 1
	users = append(users, user)
	return user
}
