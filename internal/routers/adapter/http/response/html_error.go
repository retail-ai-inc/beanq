package response

import (
	"fmt"
	htmlpkg "html"
	"net/http"
)

// ReturnHtml escapes backend error text before rendering the OAuth error page.
func ReturnHtml(w http.ResponseWriter, errorString string) {
	html := `<html>
	<head>
		<meta charset="UTF-8">
		<title>Error</title>
	</head>
	<body>
		<div style="text-align:center;font-weight:bold;margin-top:40vh;">%s</div>
	</body></html>`

	w.Header().Set("Content-Type", "text/html;charset=UTF-8")
	nhtml := fmt.Sprintf(html, htmlpkg.EscapeString(errorString))
	w.WriteHeader(http.StatusInternalServerError)
	_, _ = w.Write([]byte(nhtml))
}
