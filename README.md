# Secure Full-Stack Todo App (Go + Next.js)

A full-stack todo application focused on secure user authentication and relational data handling. I built this project to learn how to connect a high-performance Go backend with a modern Next.js frontend while implementing industry-standard security practices.

## Key Features

- **Secure Authentication:** Passwords are securely hashed using `bcrypt` before saving to the database. Session management is handled statelessly via `JWT (JSON Web Tokens)`.
- **Auth Middleware:** A custom middleware in Go protects sensitive endpoints. It intercepts incoming requests, validates the JWT from the Authorization header, and extracts the user ID.
- **Relational Database:** Built with PostgreSQL. Every todo item is strictly tied to a specific user via foreign keys with `ON DELETE CASCADE` constraints to prevent orphaned data.
- **Dynamic Frontend:** Powered by Next.js and TypeScript. Tokens are managed via `localStorage` and automatically appended to API requests to fetch user-specific data.

## Tech Stack

- **Backend:** Go, Gin Web Framework
- **Frontend:** Next.js (App Router), TypeScript, Tailwind CSS
- **Database:** PostgreSQL
- **Security:** JWT, Bcrypt

## Database Schema

```sql
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE todos (
    id SERIAL PRIMARY KEY,
    user_id INT REFERENCES users(id) ON DELETE CASCADE,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    is_completed BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
