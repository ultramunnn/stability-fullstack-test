package handlers

import (
	"strconv"

	"stability-test-task-api/models"
	"stability-test-task-api/store"

	"github.com/gofiber/fiber/v2"
)

func GetTasks(c *fiber.Ctx) error {
	tasks := store.GetAllTasks()
	return c.JSON(tasks)
}

/*
1. BUG: GetTask mengembalikan status code yang salah
Response sekarang:
{
   "error":"task not found"
}

padahal seharusnya:
404 Not Found

2. BUG: Error parsing ID diabaikan
Logic yang ada:
GET /tasks/abc
akan menjadi:
id = 0 sistem akan mencari task dengan id 0
Padahal seharusnya 400 bad request
Saya menambahkan jika id tidak sesuai maka akan terjadi 400 bad request

*/

func GetTask(c *fiber.Ctx) error {
	idParam := c.Params("id")

	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid id",
		})
	}
	task := store.GetTaskByID(id)

	if task == nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Task not found",
		})
	}

	return c.JSON(task)
}

/*
1. BUG: Tidak ada validasi CreateTask
User bisa mengirim data kosong {} atau { "title": "" }
Saya menambahkan validasi supaya title wajib tidak boleh kosong

3. BUG: User bisa menentukan ID sendiri
Sekarang:
POST

	{
	   "id":9999,
	   "title":"Hack"
	}

Padahal ID harus dibuat oleh server secara otomatis bukan dari user
Saya menambahkan fungsi NextID untuk generate id secara otomatis

4. BUG: CreateTask tidak mengembalikan status 201
Sekarang:
statusnya 200 OK padahal seharusnya 201 Created

5. BUG: Tidak ada Content-Type validation
Body parser bisa menerima apa saya type nya contoh: Content-Type: text/plain
Saya menambahkan validasi supaya Content-Type hanya bisa json

6. Validasi error handling invalid request body
*/
func CreateTask(c *fiber.Ctx) error {
	var task models.Task

	if !c.Is("json"){
		return c.Status(fiber.StatusUnsupportedMediaType).JSON(fiber.Map{
			"error" : "Content-Type must be application/json",
		})
	}

	if err := c.BodyParser(&task); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error" : "Invalid request body",
		})
	}

	if task.Title == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Task is required",
		})
	}

	//fungsi dari NextID dipanggil disini agar id dibuat otomatis diserver
	task.ID = store.NextID()
	store.AddTask(task)

	return c.Status(fiber.StatusCreated).JSON(task)
}

/*
1. BUG: Error parsing ID diabaikan
Logic yang ada:
GET /tasks/abc
Akan menjadi:
id = 0 sistem akan mencari task dengan id 0
Padahal seharusnya 400 bad request
Saya menambahkan jika id tidak sesuai maka akan terjadi 400 bad request

2. BUG: DeleteTask selalu sukses
Sekarang:
DELETE /tasks/999 tetap terhapus padahal datanya tidak ada padahal seharusnya 404
*/
func DeleteTask(c *fiber.Ctx) error {
	idParam := c.Params("id")

	id, err := strconv.Atoi(idParam)

	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid id",
		})
	}
	deleted := store.DeleteTask(id)

	if !deleted {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Task not found",
		})
	}

	return c.JSON(fiber.Map{
		"message": "Deleted",
	})
}

/*  Add One Improvement
Menambahkan handler UpdateTask
*/



func UpdateTask(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid task id",
		})
	}

	var req models.UpdateTaskRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	if req.Title != nil && *req.Title == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "title cannot be empty",
		})
	}

	task := store.UpdateTask(id, req.Title, req.Done)

	if task == nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "task not found",
		})
	}

	return c.JSON(task)
}