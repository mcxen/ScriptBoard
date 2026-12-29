# SBA component packages through MCP

SBA v1 tools complement the existing widget, bar and table developer tools.
They use data attached as standard padded base64; no file paths, URLs or
transport changes are needed. Attachments are limited to 5 MiB of archive
bytes to fit the existing JSON message envelope.

| Tool | Arguments | Result |
| --- | --- | --- |
| `sba_inspect` | `packageBase64` | Offline archive validation, publication listing, window names, provider adapter, host API minimum, format version, archive byte count and SHA-256. Does not run provider or return its source. |
| `sba_install` | `packageBase64` | Install/update via the running app's standard component-package importer. Result contains stable package ID, local component ID, version, and previous-archive availability. |
| `sba_list` | none | List installed SBA artifact IDs, local component IDs, versions and previous-archive availability. |
| `sba_export` | `id`, optional `previous` boolean (default false) | Inspection metadata plus `packageBase64` containing exact original authored archive bytes. |

Standalone MCP supports offline `sba_inspect`. The other three tools require
the running ScriptBoard app and report an unavailable host otherwise.
Read-only MCP blocks installation/update; inspection, listing and original
artifact export remain read tools. Legacy ZIP remains supported by the
normal file importer but these methods intentionally accept SBA v1 only.

The app's importer decides provider/platform compatibility, protects locally
edited code from overwrite, preserves compatible table rows and placement,
and keeps the prior authored version. There is no separate MCP installer
and no automatic force flag. Exports contain the original authored package,
not live settings, database rows, cookies, or runtime storage. Reinstallation
of an exported older archive uses the same import compatibility checks.
