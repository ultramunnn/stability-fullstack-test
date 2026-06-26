# Stability Team Technical Test

This repository contains a simple Task Manager API built with Go and Fiber.
Your task is to improve the stability and correctness of this system.

## Setup

Install dependencies:
go mod tidy

Run the server:
go run main.go

Server will run at:
http://localhost:3000

## Available Endpoints

GET /tasks  
GET /tasks/:id  
POST /tasks  
DELETE /tasks/:id                                                          
PATCH /tasks/:id

## Your Tasks

1. Run the project
2. Identify issues or bugs
3. Fix the issues
4. Add one improvement to the project

Examples of improvements:

- input validation
- better error handling
- improved API responses
- code refactoring

## What changed

- Fixed `GET /tasks/:id` to return `400` for invalid IDs and `404` when task is missing
- Added JSON body validation for `POST /tasks`, including required `title` and `Content-Type: application/json`
- Disabled client-supplied `id` on create and generated IDs automatically on the server
- Fixed `DELETE /tasks/:id` to return `404` when the task does not exist
- Added `PATCH /tasks/:id` to update task fields safely

## Submission

Submit a GitHub repository containing:

- your updated code
- a README explaining:
  - what issues you found
  - how you fixed them
  - what improvement you added
