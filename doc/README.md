# Simple User Management API

## Cara Kerja Backend

```
Client
   ↓
HTTP Request
   ↓
Go Backend
   ↓
Process Data
   ↓
HTTP Response
   ↓
Client
```

- **Client** : aplikasi yang mengirim request ke server, contohnya browser, aplikasi mobile, Postman, atau service lain.
- **Server** : aplikasi yang menerima request dari client, memproses data, lalu mengirim balik response. Di project ini servernya adalah program Go yang jalan di port 8080.
- **Request** : permintaan dari client ke server. Isinya ada method (GET, POST, PUT, DELETE), URL, header, dan body (kalau ada).
- **Response** : balasan dari server ke client. Isinya ada status code (200, 201, 400, 404, dll), header, dan body (di sini pakai JSON).

Contoh alurnya di project ini: client akses `GET /users?name=budi` → handler terima request → service cari user → repository ambil data dari slice → hasilnya dikirim balik dalam bentuk JSON.

## Struktur Project

```
simple-user-api/
├── doc/
│   └── README.md          -> dokumentasi
├── handler/
│   └── user_handler.go    -> terima request & kirim response JSON
├── model/
│   └── user.go            -> struct User + method
├── repository/
│   └── user_repository.go -> data user (disimpan di slice)
├── service/
│   └── user_service.go    -> logic (cari user, validasi, dll)
├── go.mod
└── main.go                -> latihan dasar go + jalankan server
```

## Cara Menjalankan

```
go run main.go
```

Server jalan di `http://localhost:8080`

## Endpoint

| Method | URL                | Keterangan                   |
|--------|--------------------|------------------------------|
| GET    | /hello             | test server                  |
| GET    | /users             | ambil semua user             |
| GET    | /users?name=budi   | cari user berdasarkan nama   |
| POST   | /users             | tambah user baru             |

Contoh:

```
curl http://localhost:8080/users
curl "http://localhost:8080/users?name=budi"
curl -X POST http://localhost:8080/users -d '{"nama":"Rudi","email":"rudi@mail.com","gender":"L"}'
```
