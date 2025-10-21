# Go Ecommerce API

This repository contains a Go application for managing products and their prices, including functionalities for CRUD
operations and seeding the database with initial data.

## Project Structure

1. **cmd/**: Contains the main application and seed command entry points.

    - `server/main.go`: The main application entry point, serves the REST API.
    - `seed/main.go`: Command to seed the database with initial product data.

2. **app/**: Contains the application logic.
3. **sql/**: Contains a very simple database migration scripts setup.
4. **models/**: Contains the data models and repositories used in the application.
5. `.env`: Environment variables file for configuration.

## Setup Code Repository

1. Create a github/bitbucket/gitlab repository and push all this code as-is.
2. Create a new branch, and provide a pull-request against the main branch with your changes. Instructions to follow.

## Requirements

- **Go**: 1.25.3
- **Main packages**:
    - GORM (ORM and PostgreSQL driver)
    - UUID, Decimal (data types)
    - Godotenv (environment config)
    - Testify (testing)

## Application Setup

- Ensure you have Go installed on your machine.
- Ensure you have Docker installed on your machine.
- Copy the environment file: `make env` (creates `.env` from `.env.example`)
- Important makefile targets:
    - `make tidy`: will install all dependencies.
    - `make docker-up`: will start the required infrastructure services via docker containers.
    - `make seed`: ⚠️ Will destroy and re-create the database tables.
    - `make test`: Will run the tests.
    - `make run`: Will start the application.
    - `make docker-down`: Will stop the docker containers.

Follow up for the assignment here: [ASSIGNMENT.md](ASSIGNMENT.md)
