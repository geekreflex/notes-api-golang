package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/geekreflex/notes-api/internal/models"
	"github.com/geekreflex/notes-api/internal/repository"
	"github.com/geekreflex/notes-api/pkg/response"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type NoteHandler struct {
	repo *repository.NoteRepository
}

func NewNoteHandler(repo *repository.NoteRepository) *NoteHandler {
	return &NoteHandler{repo: repo}
}

func getUserID(c *gin.Context) uint {
	return c.MustGet("userID").(uint)
}

func (h *NoteHandler) GetAllNotes(c *gin.Context) {
	notes, err := h.repo.GetAll(getUserID(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to fetch notes")
		return
	}
	response.Success(c, http.StatusOK, "Notes fetched successfully", notes)
}

func (h *NoteHandler) GetNoteById(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid note ID")
		return
	}

	note, err := h.repo.GetByID(uint(id), getUserID(c))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(c, http.StatusNotFound, "Note not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, "Failed to fetch note")
		return
	}

	response.Success(c, http.StatusOK, "Note fetched successfully", note)
}

func (h *NoteHandler) CreateNote(c *gin.Context) {
	var input models.CreateNoteInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, "Title is required")
		return
	}

	note := models.Note{
		UserID:  getUserID(c),
		Title:   input.Title,
		Content: input.Content,
	}

	if err := h.repo.Create(&note); err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to create note")
		return
	}

	response.Success(c, http.StatusCreated, "Note created successfully", note)
}

func (h *NoteHandler) UpdateNote(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid note ID")
		return
	}

	note, err := h.repo.GetByID(uint(id), getUserID(c))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(c, http.StatusNotFound, "Note not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, "Failed to fetch note")
		return
	}

	var input models.UpdateNoteInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	if input.Title != "" {
		note.Title = input.Title
	}
	if input.Content != "" {
		note.Content = input.Content
	}

	if err := h.repo.Update(note); err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to update note")
		return
	}

	response.Success(c, http.StatusOK, "Note updated successfully", note)
}

func (h *NoteHandler) DeleteNote(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid note ID")
		return
	}

	if _, err := h.repo.GetByID(uint(id), getUserID(c)); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(c, http.StatusNotFound, "Note not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, "Failed to fetch note")
		return
	}

	if err := h.repo.Delete(uint(id), getUserID(c)); err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to delete note")
		return
	}

	response.Success(c, http.StatusOK, "Note deleted successfully", nil)
}
