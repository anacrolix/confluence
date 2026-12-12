package confluence

import (
	"mime"
	"net/http/httptest"
	"testing"

	"github.com/anacrolix/log"
)

func TestHandlerDefaultInit(t *testing.T) {
	var h Handler
	h.init()
}

func TestHandlerInitLog(t *testing.T) {
	var h Handler
	h.Logger = new(log.Logger)
	*h.Logger = log.Default.FilterLevel(log.NotSet)
	h.init()
}

func TestSetFilenameContentDisposition(t *testing.T) {
	w := httptest.NewRecorder()
	const filename = "sample file.txt"
	setFilenameContentDisposition(w, filename)

	header := w.Header().Get("Content-Disposition")
	disposition, params, err := mime.ParseMediaType(header)
	if err != nil {
		t.Fatalf("invalid Content-Disposition %q: %v", header, err)
	}
	if disposition != "inline" || params["filename"] != filename {
		t.Errorf("Content-Disposition = %q, want inline with filename %q", header, filename)
	}
}
