# Threadly RESTful API

A simple RESTful API for a social media-like application built with Go.

## Features
- User registration and management
- Post CRUD (Create, Read, Update, Delete)
- Comment management for posts
- API Key Authentication
- Environment-based configuration

## Tech Stack
- **Language**: Go
- **Framework/Router**: httprouter
- **Database**: MySQL
- **Logging**: Logrus
- **Configuration**: Viper
- **Validation**: go-playground/validator

## Prerequisites
- Go 1.26 or later
- MySQL Database

## Setup
1. Clone the repository
2. Create `.env` file from `.env.example`
3. Configure your database and API Key in `.env`
4. Run database migrations (available in `database/migrations`)
5. Run the application:
   ```bash
   go run cmd/main.go
   ```

## API Documentation
The API specification is available in `docs/api.json` (OpenAPI 3.1.0).
Manual test cases can be found in `test/manual-test.http`.
