# SBA component packages through MCP

An `.sba` contains a manifest, `component.ir.json`, one provider, and optional
resources. Declare the component's supported windows in one package.

## Version compatibility

`sba_create` was added on `main` in `b2f7d90`, after v0.3.15. Check the
connected server's `tools/list` before using it. On v0.3.15, build the archive
with the [local SBA CLI](sba.md#作者打包提取展示比较版本), then use
`sba_install` with a writable running app or import the `.sba` through the app.
The v0.3.15 app already provides `sba_inspect`, `sba_install`, `sba_list` and
`sba_export`; it does not provide `sba_create`.

## Create a package

When the tool schema includes `sba` in the kind enum, omit `kind` for a unified module. The host uses one snapshot for all windows. Override `card`, `panel` or `detail` with an `h()` tree as needed. See [the responsive example](../examples/sba/focus). With a full definition, declare windows in the IR only.

```json
{
  "manifest": {"id": "steps", "name": "Steps", "version": "1.0.0"},
  "source": "export default {render(env) {return {title:'Steps', big:120, sub:'Today'}}}"
}
```

For an existing JS provider, keep the explicit kind

```json
{
  "manifest": {
    "id": "photo-count",
    "name": "Photo count",
    "version": "1.0.0",
    "kind": "js",
    "presentation": {
      "windows": ["home", "desktop", "detail"],
      "primaryWindow": "home",
      "detailLayout": "full"
    }
  },
  "source": "export function meta(){return {name:'Photo count',version:'1.0.0'}} export function render(){return {title:'Photos',big:'8'}}"
}
```

For `js`, `bar` and `table` the service derives the native definition and file
name. A bar's XML ID must equal the package ID. Table source is a JSON string
with a `columns` array. For `model-js` provide the full `definition` object,
including the views and windows. Use `readme`, `changelog`, `mock`,
`previewBase64` and `previewDarkBase64` for optional authored resources.

By default decode `packageBase64` into `filename`. To install directly, first
check `app_info.componentPackage.canInstall` and set `install: true`. This
returns `installed` with the package ID and local component ID. Use the local
ID for placement and the stable package ID for export. For an update, reuse
the package ID, increment the version and supply the complete component,
including all resources. Use `sba_export` to retrieve the installed archive.

On builds that provide `sba_create`, use it for new work; `bar_save` and
`plugin_save` maintain existing legacy components. Attachments use standard
padded base64 and have a 5 MiB archive limit. The complete JSON message,
including uncompressed sources and previews, must fit 8 MiB.

## Tool reference

| Tool | Arguments | Result |
| --- | --- | --- |
| `sba_create` | `manifest`, `source`, optional `definition`, resources and `install` | Inspection metadata and filename with either `packageBase64` or `installed`. |
| `sba_inspect` | `packageBase64` | Offline archive validation, publication listing, window names, provider adapter, host API minimum, format version, archive byte count and SHA-256. Does not run provider or return its source. |
| `sba_install` | `packageBase64` | Install/update via the running app's standard component-package importer. Result contains stable package ID, local component ID, version, and previous-archive availability. |
| `sba_list` | none | List installed SBA artifact IDs, local component IDs, versions and previous-archive availability. |
| `sba_export` | `id`, optional `previous` boolean (default false) | Inspection metadata plus `packageBase64` containing exact original authored archive bytes. |

Standalone MCP supports `sba_inspect` and, on builds that expose it,
`sba_create` without installation.
Installation, listing and export require the running ScriptBoard app.
Read-only MCP allows packaging, inspection, listing and export. It blocks
both `sba_install` and `sba_create` with `install: true`. Legacy ZIP remains supported by the
normal file importer but these methods intentionally accept SBA v1 only.

The app's importer decides provider/platform compatibility, protects locally
edited code from overwrite, preserves compatible table rows and placement,
and keeps the prior authored version. There is no separate MCP installer
and no automatic force flag. Exports contain the original authored package,
not live settings, database rows, cookies, or runtime storage. Reinstallation
of an exported older archive uses the same import compatibility checks.
