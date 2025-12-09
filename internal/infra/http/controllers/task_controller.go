package controllers

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/BohdanBoriak/boilerplate-go-back/internal/app"
	"github.com/BohdanBoriak/boilerplate-go-back/internal/domain"
	"github.com/BohdanBoriak/boilerplate-go-back/internal/infra/database"
	"github.com/BohdanBoriak/boilerplate-go-back/internal/infra/http/requests"
	"github.com/BohdanBoriak/boilerplate-go-back/internal/infra/http/resources"
)

type TaskController struct {
	taskService app.TaskService
}

func NewTaskController(ts app.TaskService) TaskController {
	return TaskController{
		taskService: ts,
	}
}

func (c TaskController) Save() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := r.Context().Value(UserKey).(domain.User)
		task, err := requests.Bind(r, requests.TaskRequest{}, domain.Task{})
		if err != nil {
			log.Printf("TaskController.Save(request.Bind): %s", err)
			BadRequest(w, err)
			return
		}

		task.UserId = user.Id
		task.Status = domain.NewTaskStatus

		task, err = c.taskService.Save(task)
		if err != nil {
			log.Printf("TaskController.Save(c.taskService.Save(task)): %s", err)
			InternalServerError(w, err)
			return
		}

		taskDto := resources.TaskDto{}
		taskDto = taskDto.DomainToDto(task)
		Success(w, taskDto)
	}

}

func (c TaskController) FindList() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := r.Context().Value(UserKey).(domain.User)

		status := ""
		if r.URL.Query().Has("status") {
			status = r.URL.Query().Get("status")
		}

		search := ""
		if r.URL.Query().Has("search") {
			search = r.URL.Query().Get("search")
		}

		var deadline *time.Time = nil
		if r.URL.Query().Has("deadline") {
			deadlineStr := r.URL.Query().Get("deadline")
			t, err := time.Parse("2006-01-02", deadlineStr)
			if err != nil {
				log.Printf("TaskController.FindList()(time.Parse(2006-01-02 deadlineStr: %s", err)
				InternalServerError(w, err)
				return
			}
			deadline = &t
		}

		filters := database.TasksFilters{
			UserId:   user.Id,
			Status:   status,
			Search:   search,
			Deadline: deadline,
		}

		tasks, err := c.taskService.FindList(filters)
		if err != nil {
			log.Printf("TaskController.Save(c.taskService.Save(task)): %s", err)
			InternalServerError(w, err)
			return
		}

		tasksDto := resources.TasksDto{}
		tasksDto = tasksDto.DomainToDto(tasks)
		Success(w, tasksDto)
	}

}

func (c TaskController) Find() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := r.Context().Value(UserKey).(domain.User)
		task := r.Context().Value(TaskKey).(domain.Task)

		if user.Id != task.UserId {
			err := errors.New("acces denied")
			Forbidden(w, err)
			return
		}

		taskDto := resources.TaskDto{}
		taskDto = taskDto.DomainToDto(task)
		Success(w, taskDto)
	}

}

func (c TaskController) SoftDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		taskIdStr := r.URL.Query().Get("taskId")
		if taskIdStr == "" {
			BadRequest(w, errors.New("missing taskId parameter"))
			return
		}

		taskIdUint, err := strconv.ParseUint(taskIdStr, 10, 64)
		if err != nil {
			BadRequest(w, errors.New("invalid taskId parameter"))
			return
		}
		_, err = c.taskService.Find(taskIdUint)

		if err != nil {
			BadRequest(w, errors.New("invalid taskId parameter"))
			return
		}

		task, err := c.taskService.SoftDelete(uint64(taskIdUint))
		if err != nil {
			log.Printf("TaskController.SoftDelete(c.taskService.SoftDelte(id)): %s", err)
			InternalServerError(w, err)
			return
		}

		taskDto := resources.TaskDto{}
		taskDto = taskDto.DomainToDto(task)
		Success(w, taskDto)
	}

}

func (c TaskController) HardDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		taskIdStr := r.URL.Query().Get("taskId")
		if taskIdStr == "" {
			BadRequest(w, errors.New("missing taskId parameter"))
			return
		}

		taskIdUint, err := strconv.ParseUint(taskIdStr, 10, 64)
		if err != nil {
			BadRequest(w, errors.New("invalid taskId parameter"))
			return
		}
		_, err = c.taskService.Find(taskIdUint)

		if err != nil {
			BadRequest(w, errors.New("invalid taskId parameter"))
			return
		}

		err = c.taskService.HardDelete(uint64(taskIdUint))
		if err != nil {
			log.Printf("TaskController.SoftDelete(c.taskService.SoftDelte(id)): %s", err)
			InternalServerError(w, err)
			return
		}

		Success(w, nil)
	}

}

func (c TaskController) Update() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := r.Context().Value(UserKey).(domain.User)
		task := r.Context().Value(TaskKey).(domain.Task)

		if task.UserId != user.Id {
			err := errors.New("access denied")
			Forbidden(w, err)
			return
		}

		updatedTask, err := requests.Bind(r, requests.TaskRequest{}, domain.Task{})
		if err != nil {
			log.Printf("TaskController.Update(requests.Bind): %s", err)
			BadRequest(w, err)
			return
		}

		task.Status = updatedTask.Status

		task, err = c.taskService.Update(task)
		if err != nil {
			log.Printf("TaskController.Update(c.taskService.Update): %s", err)
			InternalServerError(w, err)
			return
		}

		taskDto := resources.TaskDto{}.DomainToDto(task)
		Success(w, taskDto)
	}
}
