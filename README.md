# Kumbuka SDK

Go SDK and development tooling for Kumbuka plugins.

## Install a plugin

1. Download the plugin's `.kumbukaplugin` file.
2. Open **Administration → Plugins** in Kumbuka.
3. Upload the package and select **Install and enable**.

For plugin development, SDK usage, manifests, capabilities, package formats, and the wire protocol, see the [Kumbuka documentation](https://kumbuka.me/development/plugins/).

## Plugin settings and resources

Plugins can declare boolean feature-toggle `settings` modules, typed singleton `settings` groups, and repeatable `admin-resource` records. Typed fields support text, textarea, URL, secret, boolean, select, and color controls. Repeatable admin resources can also use bounded `list` fields with typed columns for structured row editors. Kumbuka renders and validates the administrator UI, namespaces persisted values by plugin ID, and encrypts `secret` fields at rest.

Typed singleton settings use `fields` on a `settings` module. The owning plugin reads them through `Settings().Get("<module>.<field>")`; the host returns manifest defaults when no administrator value has been saved yet. Repeatable records continue to use `Resources()`. A plugin needs `settings:read` to read either form.

## Rendered artifacts

Plugins may request `artifacts:write` to publish bounded, passive SVG output using `Artifacts().Put`, or execute a packaged browser-free JavaScript renderer and publish its SVG using `Artifacts().Render`. The renderer is always loaded from the calling plugin’s validated package; it does not receive filesystem, network, or process APIs. The SDK defines the transport and passive SVG validation, not database access.

Kumbuka persists generated SVGs against the current page revision and authorizes every read; `kumbuka-cli` publishes content-addressed files into a generated static site. A plugin never chooses the storage namespace or public asset URL.

## Outbound HTTP

Plugins that declare `network:http` can make bounded HTTP(S) requests with `HTTP().Do`. Kumbuka performs the network I/O and enforces host limits, redirect policy, destination validation, and response bounds. A plugin must additionally declare `network:private` before requesting an administrator-configured private IP and `network:insecure-tls` before disabling origin certificate verification.

The HTTP capability is intentionally generic: provider URLs, credentials, request headers, and protocol behavior belong to the plugin rather than Kumbuka core.

## License

Licensed under the [Apache License 2.0](./LICENSE).

### Selecting a WASM compiler

`kumbuka-plugin build --compiler=go` uses the standard Go compiler (the default).
`kumbuka-plugin build --compiler=tinygo` uses an installed `tinygo` executable with
its `wasip1` target, `c-shared` reactor mode, and stripped debug information.
Both produce the same `.kumbukaplugin` format and host ABI. Declarative plugins
need no compiler. Invalid compiler names fail explicitly; compilation errors
never silently fall back to another compiler.

TinyGo can substantially reduce guest size and memory usage, but compatibility
and performance depend on the plugin's Go dependencies. Test plugin behavior
with the intended Kumbuka runtime before distributing a TinyGo build. Install a
TinyGo release compatible with the Go version in the plugin's module.

## Source resolvers

A WASM plugin may register a read-only source resolver for a named scheme. The host dispatches the text following the scheme to the resolver and passes the returned literal text to the normal fenced code renderer. The renderer does not depend on the resolver plugin.

```yaml
modules:
  - type: source-resolver
    id: repository-source
    scheme: repository
```

Register the matching module with `sdk.RegisterSourceResolver("repository-source", resolve)`, where `resolve` has signature `func(string) (string, error)`. Use existing host permissions to retrieve the source; the module grants no additional file or network privileges. Schemes are unique among active plugins, and built-in file/attachment and common URL schemes are reserved. The host bounds text size and rejects invalid UTF-8. Only references explicitly authored in the original Markdown may be resolved. The host owns authorization and renderer dispatch; resolver output is literal text, never reparsed as Markdown.
