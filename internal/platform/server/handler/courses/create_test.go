package courses

import (
	"bytes"
	"encoding/json"
	"golang-clean/internal/platform/storage/storagemocks"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestHandler_Create(t *testing.T) {
	courseRepository := new(storagemocks.MockCourseRepository)

	courseRepository.On("Save", mock.Anything, mock.AnythingOfType("mooc.Course")).Return(nil)

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/courses", CreateHandler(courseRepository))
	t.Run("given an invalid request it returns a 400", func(t *testing.T) {
		createCoursesReq := createRequest{
			ID:   "123e4567-e89b-12d3-a456-426614174000",
			Name: "DemoCourse",
		}

		b, err := json.Marshal(createCoursesReq)
		require.NoError(t, err)

		req, err := http.NewRequest(http.MethodPost, "/courses", bytes.NewBuffer(b))
		require.NoError(t, err)

		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		res := rec.Result()
		defer res.Body.Close()

		require.Equal(t, http.StatusBadRequest, res.StatusCode)
	})

	t.Run("given a valid request it returns a 201", func(t *testing.T) {
		createCoursesReq := createRequest{
			ID:       "123e4567-e89b-12d3-a456-426614174000",
			Name:     "DemoCourse",
			Duration: "2h",
		}

		b, err := json.Marshal(createCoursesReq)
		require.NoError(t, err)

		req, err := http.NewRequest(http.MethodPost, "/courses", bytes.NewBuffer(b))
		require.NoError(t, err)

		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		res := rec.Result()
		defer res.Body.Close()

		require.Equal(t, http.StatusCreated, res.StatusCode)

		courseRepository.AssertExpectations(t)
	})
}
