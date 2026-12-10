package sdk

import "github.com/kumbuka-me/sdk/internal/api"

// ValidSourceScheme reports whether a plugin may own a source scheme.
func ValidSourceScheme(scheme string) bool { return api.ValidSourceScheme(scheme) }

// RegisterSourceResolver registers a read-only resolver for a manifest source-resolver module.
func RegisterSourceResolver(id string, resolve func(string) (string, error)) {
	if resolve == nil {
		panic("nil source resolver")
	}
	RegisterModule(id, func(request Request) Result {
		if request.Stage != "source-resolve" {
			return Result{Error: "unsupported source resolver request"}
		}
		content, err := resolve(request.Source)
		if err != nil {
			return Failure(err)
		}
		return Text(content)
	})
}
