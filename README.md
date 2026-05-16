Create a file named:

```text
README.md
```

inside your project folder and paste this complete content:

````md
# Golang Authentication Backend

A simple backend authentication system built using Golang, Gin Framework, GORM, SQLite, JWT Authentication, and Role-Based Authorization.

---

## Features

- User Signup API
- User Login API
- Password Hashing using bcrypt
- JWT Authentication
- Protected Routes
- Role-Based Access Control
- SQLite Database Integration
- Admin and User Roles

---

## Technologies Used

- Golang
- Gin Framework
- GORM
- SQLite
- JWT
- bcrypt

---

## Project Structure

```bash
golang-auth-assignment/
│
├── database/
│   └── database.go
│
├── handlers/
│   └── auth.go
│
├── middleware/
│   └── jwt.go
│
├── models/
│   └── user.go
│
├── routes/
│   └── routes.go
│
├── main.go
├── go.mod
├── go.sum
└── README.md
````

---

## Installation & Setup

### Clone Repository

```bash
git clone <your-repository-link>
```

### Move to Project Folder

```bash
cd golang-auth-assignment
```

### Install Dependencies

```bash
go mod tidy
```

### Run Server

```bash
go run main.go
```

Server will start on:

```text
http://localhost:8080
```

---

## API Endpoints

### 1. Signup

**POST** `/signup`

Request Body:

```json
{
  "name":"Pritam",
  "email":"admin@test.com",
  "password":"123456",
  "role":"admin"
}
```

Response:

```json
{
  "message":"User registered successfully"
}
```

---

### 2. Login

**POST** `/login`

Request Body:

```json
{
  "email":"admin@test.com",
  "password":"123456"
}
```

Response:

```json
{
  "token":"JWT_TOKEN"
}
```

---

### 3. Profile

**GET** `/profile`

Headers:

```text
Authorization: Bearer JWT_TOKEN
```

Response:

```json
{
  "id":1,
  "name":"Pritam",
  "email":"admin@test.com",
  "role":"admin"
}
```

---

### 4. Users List (Admin Only)

**GET** `/users`

Headers:

```text
Authorization: Bearer JWT_TOKEN
```

Response:

```json
[
  {
    "id":1,
    "name":"Pritam",
    "email":"admin@test.com",
    "role":"admin"
  }
]
```

---

## Authentication Flow

1. User signs up with email and password.
2. Password is hashed using bcrypt before storing in database.
3. User logs in using credentials.
4. JWT token is generated after successful login.
5. Protected APIs require JWT token in Authorization header.
6. Middleware validates token before granting access.

---

## Roles

### Admin

* Can access all users list.

### User

* Can access only own profile.

---

## Database

SQLite database is used for storing user information.

Database file:

```text
users.db
```

---

## Author

Pritam Gangurde

* Email: [pritamgangurde18@gmail.com](mailto:pritamgangurde18@gmail.com)
* GitHub: [https://github.com/pritt18](https://github.com/pritt18)
* LinkedIn: [https://www.linkedin.com/in/pritam-gangurde-b51528249](https://www.linkedin.com/in/pritam-gangurde-b51528249)

```
```
