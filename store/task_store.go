package store

import "stability-test-task-api/models"

var Tasks = []models.Task{
	{ID: 1, Title: "Learn Go", Done: false},
	{ID: 2, Title: "Build API", Done: false},
}

func GetAllTasks() []models.Task {
	return Tasks
}

/* 1. BUG: GetTaskByID mengembalikan pointer ke variabel loop
Sekarang: &t adalah copy efek besarnya muncul ketika ada update
misal ada endpoint PATCH /tasks/:id nanti yan berubah bukan datanya tetapi salinan copy dari alamat
*/

func GetTaskByID(id int) *models.Task {
	for i := range Tasks {
		if Tasks[i].ID == id {
			return &Tasks[i]
		}
	}
	return nil
}

func AddTask(task models.Task) {
	Tasks = append(Tasks, task)
}

/*
1. BUG: DeleteTask tidak berhenti setelah delete
Saya menambahkan return bool supaya tidak terjadi looping delete
*/
func DeleteTask(id int) bool {
	for i, t := range Tasks {
		if t.ID == id {
			Tasks = append(Tasks[:i], Tasks[i+1:]...)
			return true
		}
	}
	return false
}

/* func NextID berfungsi untuk memabahkan id secara otomatis*/
func NextID() int {
	maxID := 0
	for _, t := range Tasks {
		if t.ID > maxID {
			maxID = t.ID
		}
	}
	return maxID + 1
}


/* Add One Improvement
fungsi update task
*/

func UpdateTask(id int, title *string, done *bool) *models.Task {
	task := GetTaskByID(id)

	if task == nil {
		return nil
	}

	if title != nil {
		task.Title = *title
	}

	if done != nil {
		task.Done = *done
	}

	return task

}
