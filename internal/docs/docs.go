// This package embeds the swagger-ui dist files and a custom
// swagger-initializer.js. Updating the embedded file is as simple as replacing
// the dist folder with the new upstream files from an upstream release.
//
// Releases page: https://github.com/swagger-api/swagger-ui/releases
//
// Current swagger-ui version: 5.32.0
//

package docs

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed dist config
var f embed.FS

func NewHandler() (http.Handler, error) {
	docsFS, err := fs.Sub(f, "dist")
	if err != nil {
		return nil, err
	}

	configFS, err := fs.Sub(f, "config")
	if err != nil {
		return nil, err
	}

	configServer := http.FileServerFS(configFS)
	docsServer := http.FileServerFS(docsFS)

	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "swagger-initializer.js" {
			configServer.ServeHTTP(w, r)
		} else {
			docsServer.ServeHTTP(w, r)
		}
	})
	return h, nil
}
