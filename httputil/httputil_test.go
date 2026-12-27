package httputil

import (
	"bytes"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/bww/go-router/v2"
	"github.com/stretchr/testify/require"
)

func TestStreamMultipart(t *testing.T) {
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	file, err := form.CreateFormFile("upload", "input.txt")
	require.NoError(t, err)
	req := httptest.NewRequest(http.MethodPost, "/", &body)
	req.ContentLength = -1
	req.Header.Set("Content-Type", form.FormDataContentType())

	var names, values []string
	err = StreamMultipart((*router.Request)(req), func(part *multipart.Part) error {
		names = append(names, part.FormName())
		if part.FormName() == "upload" {
			require.Equal(t, "input.txt", part.FileName())
			// Only the headers are available until the visitor starts.
			_, err := io.WriteString(file, "payload")
			require.NoError(t, err)
			require.NoError(t, form.WriteField("label", "example"))
			require.NoError(t, form.Close())
		}
		data, err := io.ReadAll(part)
		values = append(values, string(data))
		return err
	})
	require.NoError(t, err)
	require.Equal(t, []string{"upload", "label"}, names)
	require.Equal(t, []string{"payload", "example"}, values)
}

func TestStreamMultipartErrors(t *testing.T) {
	const field = "--b\r\nContent-Disposition: form-data; name=\"label\"\r\n\r\nexample\r\n"
	request := func(body string) *router.Request {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
		req.Header.Set("Content-Type", "multipart/form-data; boundary=b")
		return (*router.Request)(req)
	}

	stop := errors.New("stop")
	calls := 0
	err := StreamMultipart(request(field+field+"--b--\r\n"), func(*multipart.Part) error {
		calls++
		return stop
	})
	require.ErrorIs(t, err, stop)
	require.Equal(t, 1, calls)

	// Missing the final boundary must not be treated as a clean EOF.
	err = StreamMultipart(request(field), func(*multipart.Part) error { return nil })
	require.Error(t, err)
}
