package transport

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/nebulosa/nebulosa/internal/model"
)

// BookService declara lo que este handler necesita del servicio.
// Definir la interfaz aquí (donde se consume) evita que transport
// dependa del tipo concreto del paquete service.
type BookService interface {
	ObtenTodoLibros() ([]*model.Book, error)
	ObtenLibroId(id int) (*model.Book, error)
	CrearLibro(libro model.Book) (*model.Book, error)
	ActulizarLibro(id int, libro model.Book) (*model.Book, error)
	EliminarLibro(id int) error
}

type BookHandler struct {
	service BookService
}

func New(s BookService) *BookHandler {
	return &BookHandler{
		service: s,
	}
}

// RegisterRoutes registra las rutas de libros en el router o grupo de Gin.
func (h *BookHandler) RegisterRoutes(r gin.IRouter) {
	r.GET("/books", h.GetAll)
	r.GET("/books/:id", h.GetByID)
	r.POST("/books", h.Create)
	r.PUT("/books/:id", h.Update)
	r.DELETE("/books/:id", h.Delete)
}

// GetAll responde GET /books con todos los libros.
func (h *BookHandler) GetAll(c *gin.Context) {
	libros, err := h.service.ObtenTodoLibros()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, libros)
}

// GetByID responde GET /books/:id con un solo libro.
func (h *BookHandler) GetByID(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	libro, err := h.service.ObtenLibroId(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, libro)
}

// Create responde POST /books con el libro recién creado.
func (h *BookHandler) Create(c *gin.Context) {
	var libro model.Book
	if err := c.ShouldBindJSON(&libro); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	created, err := h.service.CrearLibro(libro)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, created)
}

// Update responde PUT /books/:id con el libro actualizado.
func (h *BookHandler) Update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var libro model.Book
	if err := c.ShouldBindJSON(&libro); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updated, err := h.service.ActulizarLibro(id, libro)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, updated)
}

// Delete responde DELETE /books/:id sin cuerpo.
func (h *BookHandler) Delete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	if err := h.service.EliminarLibro(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

// parseID convierte el parámetro :id de la ruta a int.
// Si no es un entero válido responde 400 y devuelve false.
func parseID(c *gin.Context) (int, bool) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
		return 0, false
	}

	return id, true
}
