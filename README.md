# 💸 MoneyFlow

MoneyFlow is a RESTful personal finance API built with Go. It allows users to securely manage their income and expenses while providing a financial summary based on authenticated user data.

The project was developed following **Clean Architecture** principles to ensure maintainability, scalability, and clear separation of responsibilities.

---

# ✨ Features

- User Registration & Authentication
- JWT-based Authorization
- Password Hashing with bcrypt
- Income Management (CRUD)
- Expense Management (CRUD)
- Financial Report (Total Income, Total Expense, Balance)
- User-based Data Isolation
- Centralized Error Handling
- Structured Logging (slog)
- Unit Tests
- Dockerized Development Environment
- Continuous Integration with GitHub Actions

---

# 🛠 Tech Stack

| Technology | Purpose |
|------------|---------|
| Go | Backend Language |
| Gin | HTTP Framework |
| PostgreSQL | Database |
| pgx | PostgreSQL Driver |
| JWT | Authentication |
| bcrypt | Password Hashing |
| Docker Compose | Containerization |
| Testify | Unit Testing |
| GitHub Actions | Continuous Integration |
| slog | Structured Logging |

---

# 📄 License

This project is licensed under the MIT License.

---

# 🏛 Architecture

The project follows the **Clean Architecture** approach.

```
                HTTP Request
                     │
                     ▼
              Delivery (Gin)
                     │
                     ▼
              Usecase Layer
                     │
                     ▼
            Repository Layer
                     │
                     ▼
                PostgreSQL
```

Project structure:

```
internal/
├── database
├── delivery
├── domain
├── middleware
├── repository
└── usecase
```

---

# 🚀 Getting Started

## Clone the repository

```bash
git clone https://github.com/StarkTech-coder/MoneyFlow.git

cd MoneyFlow
```

## Configure Environment Variables

Create a `.env` file using the provided example.

```bash
cp .env.example .env
```

Example:

```env
DB_USER=
DB_PASSWORD=
DB_NAME=
DB_HOST=
DB_PORT=
JWT_SECRET=
```

## Run with Docker

```bash
docker compose up --build
```

The API will start together with PostgreSQL.

---

# 🧪 Running Tests

Run all unit tests:

```bash
go test -v ./...
```

---

# 🔐 Security

- JWT Authentication
- Password hashing using bcrypt
- User-specific data isolation
- Centralized error handling
- Structured logging using slog

---

# 📈 API Capabilities

- Register a new user
- Login and receive a JWT token
- Create, update, delete and list incomes
- Create, update, delete and list expenses
- Generate a financial report containing:
  - Total Income
  - Total Expense
  - Current Balance

---

# 📌 Future Improvements

- Swagger/OpenAPI Documentation
- Date-based Financial Reports
- Pagination
- Filtering & Sorting
- Refresh Token Support

---

# 👨‍💻 Author

**Berk Türkoğlu**

Backend Developer | Go (Golang)

GitHub: https://github.com/StarkTech-coder