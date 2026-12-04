package main

import (
	"fmt"
	"net/http"

	"simple-user-api/handler"
	"simple-user-api/model"
	"simple-user-api/service"
)

func main() {
	// Tugas 3 - variable, tipe data, loop, conditional
	appName := "Simple User API"
	version := 1
	isRunning := true
	fmt.Printf("%v (%T) | versi %v (%T) | running %v (%T)\n", appName, appName, version, version, isRunning, isRunning)

	data := []string{"Budi", "Sinta", "Andi"}
	for i, nama := range data {
		fmt.Println(i+1, nama)
	}

	fmt.Println("\n== Cek status user ==")
	for _, u := range service.GetUsers() {
		if u.Status == "active" {
			fmt.Println(u.Nama, "-> user aktif")
		} else {
			fmt.Println(u.Nama, "-> user tidak aktif")
		}

		switch u.Gender {
		case "L":
			fmt.Println("   gender: Laki-laki")
		case "P":
			fmt.Println("   gender: Perempuan")
		default:
			fmt.Println("   gender: -")
		}
	}

	// Tugas 4 - function & error handling
	fmt.Println("\n== Cari user ==")
	for _, nama := range []string{"Budi", "Joko"} {
		user, err := findUser(nama)
		if err != nil {
			fmt.Println("error:", err)
			continue
		}
		fmt.Println("user ditemukan:", user)
	}

	// Tugas 5 - struct & method
	fmt.Println("\n== Struct & Method ==")
	user := model.User{ID: 10, Nama: "Rina", Alamat: "Depok", Email: "rina@mail.com", Telepon: "08111111111", Gender: "P"}
	fmt.Println("Nama :", user.GetName())
	fmt.Println("Data :", user.AddPushData())
	user.ChangeEmail("rina.baru@mail.com")
	fmt.Println("Email setelah diganti :", user.Email)

	// Tugas 6 - http server
	http.HandleFunc("/hello", handler.Hello)
	http.HandleFunc("/users", handler.Users)

	fmt.Println("\nServer jalan di http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("gagal menjalankan server:", err)
	}
}

func findUser(name string) (string, error) {
	user, err := service.FindUser(name)
	if err != nil {
		return "", err
	}
	return user.Nama + " (" + user.Email + ")", nil
}
