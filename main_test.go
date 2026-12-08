
package main
import (
        "net/http"
        "net/http/httptest"
        "testing"
)

func TestHandler(t *testing.T) {
        req := httptest.NewRequest("GET", "/",nil)
        w := httptest.NewRecorder()
        handler(w, req)
        if w.Code != http.StatusOK {
                t.Errorf("error: %d", w.Code)
        }
}
