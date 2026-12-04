package model

import "fmt"

type User struct {
	ID      int    `json:"id"`
	Nama    string `json:"nama"`
	Alamat  string `json:"alamat"`
	Email   string `json:"email"`
	Telepon string `json:"telepon"`
	Gender  string `json:"gender"`
	Status  string `json:"status"`
}

func (u User) GetName() string {
	return u.Nama
}

// buat format data user jadi 1 baris string
func (u User) AddPushData() string {
	return fmt.Sprintf("%d | %s | %s | %s | %s | %s", u.ID, u.Nama, u.Alamat, u.Email, u.Telepon, u.Gender)
}

// pakai pointer supaya data asli nya ikut berubah
func (u *User) ChangeEmail(email string) {
	u.Email = email
}
