package changxiang

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"yxz/internal/core"
)

func TestClassGalleryVote(t *testing.T) {
	app, err := core.NewApp("../../../content", t.TempDir(), "", "mock")
	if err != nil {
		t.Fatal(err)
	}
	module := New(app)
	app.Register(module)
	legacy := `[{"id":"first","seat":1,"name":"植物医生"},{"id":"second","seat":2},{"id":"third","seat":2},{"id":"fourth","seat":3}]`
	if err := module.Restore([]byte(legacy)); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	module.Routes(mux)
	app.CommonRoutes(mux, func() any { return nil })
	var seatToken string
	call := func(method, path, data string, status int) map[string]any {
		t.Helper()
		request := httptest.NewRequest(method, path, strings.NewReader(data))
		request.Header.Set("X-Seat-Token", seatToken)
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		if response.Code != status {
			t.Fatalf("%s: status %d, expected %d", path, response.Code, status)
		}
		var result map[string]any
		if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		return result
	}
	const gallery = "/api/changxiang/gallery"
	const vote = "/api/changxiang/vote"
	const summary = "/api/changxiang/screen/state"
	call("GET", gallery, "", 401)
	seatToken = call("POST", "/api/common/join", `{"seat":1}`, 200)["token"].(string)
	if len(call("GET", gallery, "", 200)["ideas"].([]any)) != 4 {
		t.Fatal("missing legacy works")
	}
	call("POST", vote, `{"id":"first"}`, 400)
	call("POST", vote, `{"id":"second"}`, 200)
	call("POST", vote, `{"id":"second"}`, 200)
	call("POST", vote, `{"id":"third"}`, 200)
	call("POST", vote, `{"id":"fourth"}`, 409)
	call("POST", vote, `{"id":"second"}`, 200)
	counts := call("GET", summary, "", 200)["votes"].(map[string]any)
	if len(counts) != 2 || counts["second"] != float64(1) || counts["third"] != float64(1) {
		t.Fatalf("unexpected counts: %v", counts)
	}
	restored := New(app)
	data, err := module.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if err = restored.Restore(data); err != nil || !slices.Equal(restored.votes[1], []string{"second", "third"}) {
		t.Fatal("vote not restored")
	}
	call("POST", "/api/changxiang/screen/control", `{"action":"hide","id":"third"}`, 200)
	call("POST", vote, `{"id":"third"}`, 404)
	state := call("GET", gallery, "", 200)
	selected := state["selected"].([]any)
	if len(selected) != 1 || selected[0] != "second" || len(state["ideas"].([]any)) != 3 {
		t.Fatal("hidden work or vote remained")
	}
	call("POST", vote, `{"id":"fourth"}`, 200)
	module.Reset()
	if err = restored.Restore([]byte(`{"votes":{"1":"second"}}`)); err != nil || !slices.Equal(restored.votes[1], []string{"second"}) {
		t.Fatal("legacy vote not restored")
	}
	if len(call("GET", gallery, "", 200)["ideas"].([]any)) != 0 {
		t.Fatal("gallery not cleared")
	}
}
