package main

import (
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type Item struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type createItemRequest struct {
	Name string `json:"name"`
}

type updateItemRequest struct {
	Name string `json:"name"`
}

type store struct {
	mu    sync.RWMutex
	items map[string]Item
}

func newStore() *store {
	return &store{items: make(map[string]Item)}
}

func (s *store) getAll() []Item {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Item, 0, len(s.items))
	for _, v := range s.items {
		out = append(out, v)
	}
	return out
}

func (s *store) getByID(id string) (Item, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.items[id]
	return item, ok
}

func (s *store) create(name string) Item {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := uuid.New().String()
	item := Item{ID: id, Name: name, CreatedAt: time.Now().UTC()}
	s.items[id] = item
	return item
}

func (s *store) update(id string, name string) (Item, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	item, ok := s.items[id]
	if !ok {
		return Item{}, false
	}
	item.Name = name
	s.items[id] = item
	return item, true
}

func (s *store) delete(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.items[id]; !ok {
		return false
	}
	delete(s.items, id)
	return true
}

func main() {
	st := newStore()
	e := echo.New()

	e.GET("/items", func(c echo.Context) error {
		items := st.getAll()
		return c.JSON(http.StatusOK, items)
	})

	e.GET("/items/:id", func(c echo.Context) error {
		id := c.Param("id")
		item, ok := st.getByID(id)
		if !ok {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "item not found"})
		}
		return c.JSON(http.StatusOK, item)
	})

	e.POST("/items", func(c echo.Context) error {
		var req createItemRequest
		if err := c.Bind(&req); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		}
		if req.Name == "" {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "name is required"})
		}
		item := st.create(req.Name)
		return c.JSON(http.StatusCreated, item)
	})

	e.PUT("/items/:id", func(c echo.Context) error {
		id := c.Param("id")
		var req updateItemRequest
		if err := c.Bind(&req); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		}
		item, ok := st.update(id, req.Name)
		if !ok {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "item not found"})
		}
		return c.JSON(http.StatusOK, item)
	})

	e.DELETE("/items/:id", func(c echo.Context) error {
		id := c.Param("id")
		if !st.delete(id) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "item not found"})
		}
		return c.NoContent(http.StatusNoContent)
	})

	e.Logger.Fatal(e.Start(":8080"))
}
