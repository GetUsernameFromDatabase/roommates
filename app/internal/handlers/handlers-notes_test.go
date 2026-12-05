package handlers

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	g "roommates/internal/config"

	"github.com/gin-gonic/gin"
)

func TestNoteSaveError(t *testing.T) {
	t.Parallel()
	cases := []struct {
		err    error
		status int
		ok     bool
	}{
		{g.ErrorFileTooLarge, http.StatusRequestEntityTooLarge, true},
		{g.ErrorNotImage, http.StatusUnprocessableEntity, true},
		{g.ErrorTooManyFiles, http.StatusUnprocessableEntity, true},
		{g.ErrorInvalidInput, http.StatusUnprocessableEntity, true},
		{errors.New("boom"), 0, false},
	}
	for _, c := range cases {
		ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
		ctx.Request = httptest.NewRequest(http.MethodPost, "/", nil)
		status, _, ok := noteSaveError(ctx, c.err)
		if status != c.status || ok != c.ok {
			t.Errorf("%v: got %d %v", c.err, status, ok)
		}
	}
}
